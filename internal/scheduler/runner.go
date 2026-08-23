package scheduler

import (
	"context"
	"log/slog"
	"time"

	"edgeweave/internal/domain"
	"edgeweave/internal/workflow"
)

type Runner struct {
	Queue   *Queue
	Bus     *workflow.CommandBus
	Service *workflow.Service
	Logger  *slog.Logger
	Actor   string
	Idle    time.Duration
}

func (r *Runner) Run(ctx context.Context) error {
	if r.Idle <= 0 {
		r.Idle = 100 * time.Millisecond
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		item, ok := r.Queue.Dequeue()
		if !ok {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-r.Queue.Notify():
			case <-time.After(r.Idle):
			}
			continue
		}
		id := "advance-" + item.ReleaseID + "-" + time.Now().UTC().Format("150405.000000")
		_, err := r.Bus.Dispatch(ctx, id, item.ReleaseID, domain.CommandAdvance, r.Actor)
		if err != nil && r.Logger != nil {
			r.Logger.Warn("调度执行失败", "release_id", item.ReleaseID, "error", err)
		}
		if err == nil && r.Service != nil && r.Service.NeedsAdvance(item.ReleaseID) {
			r.Queue.Enqueue(item.ReleaseID, item.Priority)
		}
	}
}
