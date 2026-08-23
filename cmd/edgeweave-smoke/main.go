package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"edgeweave/internal/domain"
	"edgeweave/internal/storage"
	"edgeweave/internal/workflow"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "smoke 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("smoke 通过: 创建、排队、推进、暂停/继续、持久化和恢复均完成")
}

func run() error {
	root, err := os.MkdirTemp("", "edgeweave-smoke-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	store := storage.New(filepath.Join(root, "data"))
	service, err := workflow.NewService(store, workflow.Simulator{})
	if err != nil {
		return err
	}
	plan := domain.ReleasePlan{
		Application: "edge-agent", Version: "2026.08.23", WaveSize: 2,
		Nodes:        []domain.NodeInput{{Name: "node-a", Region: "north"}, {Name: "node-b", Region: "north"}, {Name: "node-c", Region: "east", Optional: true}},
		HealthPolicy: domain.HealthPolicy{RequiredChecks: []string{"process", "route"}, Timeout: time.Second, AllowSkip: true},
	}
	summary, err := service.Create(plan, "smoke", "smoke-create")
	if err != nil {
		return err
	}
	bus := workflow.NewCommandBus(service)
	if _, err := bus.Dispatch(context.Background(), "queue-1", summary.ID, domain.CommandQueue, "smoke"); err != nil {
		return err
	}
	if _, err := bus.Dispatch(context.Background(), "pause-1", summary.ID, domain.CommandPause, "smoke"); err != nil {
		return err
	}
	if _, err := bus.Dispatch(context.Background(), "resume-1", summary.ID, domain.CommandResume, "smoke"); err != nil {
		return err
	}
	if _, err := bus.Dispatch(context.Background(), "advance-1", summary.ID, domain.CommandAdvance, "smoke"); err != nil {
		return err
	}
	if _, err := bus.Dispatch(context.Background(), "advance-2", summary.ID, domain.CommandAdvance, "smoke"); err != nil {
		return err
	}
	restarted, err := workflow.NewService(store, workflow.Simulator{})
	if err != nil {
		return err
	}
	restored, err := restarted.Get(summary.ID)
	if err != nil {
		return err
	}
	if restored.Revision < 5 || len(restored.Events) < 5 {
		return fmt.Errorf("恢复后的修订号或事件不足: revision=%d events=%d", restored.Revision, len(restored.Events))
	}
	return nil
}
