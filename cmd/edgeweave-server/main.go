package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"edgeweave/internal/config"
	"edgeweave/internal/httpapi"
	"edgeweave/internal/observability"
	"edgeweave/internal/storage"
	"edgeweave/internal/workflow"
)

func main() {
	cfg := config.FromFlags()
	logger := observability.NewLogger(slog.LevelInfo)
	if err := cfg.Validate(); err != nil {
		logger.Error("配置无效", "error", err)
		os.Exit(2)
	}
	service, err := workflow.NewService(storage.New(cfg.DataDir), workflow.Simulator{})
	if err != nil {
		logger.Error("恢复持久化状态失败", "error", err)
		os.Exit(1)
	}
	server := httpapi.New(service, logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		logger.Info("EdgeWeave 服务启动", "addr", cfg.Addr, "data_dir", cfg.DataDir)
		if err := server.ListenAndServe(cfg.Addr); err != nil && !errors.Is(err, context.Canceled) {
			logger.Error("HTTP 服务停止", "error", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), cfg.ShutdownGrace)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil {
		logger.Error("服务关闭失败", "error", err)
		os.Exit(1)
	}
	time.Sleep(10 * time.Millisecond)
	logger.Info("EdgeWeave 服务已停止")
}
