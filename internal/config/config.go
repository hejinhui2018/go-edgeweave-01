package config

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"
)

type Config struct {
	Addr          string        `json:"addr"`
	DataDir       string        `json:"data_dir"`
	Actor         string        `json:"actor"`
	ShutdownGrace time.Duration `json:"shutdown_grace"`
}

func Default() Config {
	return Config{Addr: "127.0.0.1:8099", DataDir: "./data", Actor: "edgeweave-server", ShutdownGrace: 5 * time.Second}
}

func FromFlags() Config {
	cfg := Default()
	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP 监听地址")
	flag.StringVar(&cfg.DataDir, "data", cfg.DataDir, "持久化目录")
	flag.StringVar(&cfg.Actor, "actor", cfg.Actor, "默认操作者")
	flag.Parse()
	return cfg
}

func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("读取配置失败: %w", err)
	}
	if cfg.Addr == "" || cfg.DataDir == "" || cfg.Actor == "" {
		return cfg, fmt.Errorf("配置缺少必填项")
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Addr == "" || c.DataDir == "" || c.Actor == "" {
		return fmt.Errorf("配置不完整")
	}
	return nil
}
