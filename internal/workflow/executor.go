package workflow

import (
	"context"
	"fmt"
	"time"

	"edgeweave/internal/domain"
)

type DeploymentResult struct {
	Healthy bool
	Message string
}

type Executor interface {
	Deploy(context.Context, domain.Release, domain.Wave, domain.Node) DeploymentResult
	Verify(context.Context, domain.Release, domain.Wave, domain.Node) DeploymentResult
	Rollback(context.Context, domain.Release, domain.Wave, domain.Node) DeploymentResult
}

type Simulator struct {
	Failures map[string]int
	Delay    time.Duration
}

func (s Simulator) Deploy(ctx context.Context, _ domain.Release, _ domain.Wave, node domain.Node) DeploymentResult {
	if err := wait(ctx, s.Delay); err != nil {
		return DeploymentResult{Message: err.Error()}
	}
	if s.Failures != nil && s.Failures[node.Name] > 0 {
		return DeploymentResult{Message: fmt.Sprintf("模拟部署节点 %s 失败", node.Name)}
	}
	return DeploymentResult{Healthy: true, Message: "部署完成"}
}

func (s Simulator) Verify(ctx context.Context, _ domain.Release, _ domain.Wave, node domain.Node) DeploymentResult {
	if err := wait(ctx, s.Delay); err != nil {
		return DeploymentResult{Message: err.Error()}
	}
	if s.Failures != nil && s.Failures[node.Name] < 0 {
		return DeploymentResult{Message: fmt.Sprintf("健康检查节点 %s 失败", node.Name)}
	}
	return DeploymentResult{Healthy: true, Message: "健康检查通过"}
}

func (s Simulator) Rollback(ctx context.Context, _ domain.Release, _ domain.Wave, node domain.Node) DeploymentResult {
	if err := wait(ctx, s.Delay); err != nil {
		return DeploymentResult{Message: err.Error()}
	}
	return DeploymentResult{Healthy: true, Message: "回滚完成"}
}

func wait(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
