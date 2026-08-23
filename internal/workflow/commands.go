package workflow

import (
	"context"
	"fmt"
	"time"

	"edgeweave/internal/domain"
)

type CommandBus struct {
	service *Service
}

func NewCommandBus(service *Service) *CommandBus { return &CommandBus{service: service} }

func (b *CommandBus) Dispatch(ctx context.Context, id, releaseID, kind, actor string, options ...func(*domain.Command)) (domain.ReleaseSummary, error) {
	cmd := domain.Command{ID: id, ReleaseID: releaseID, Kind: kind, Actor: actor, At: time.Now().UTC()}
	for _, option := range options {
		option(&cmd)
	}
	if cmd.ID == "" {
		return domain.ReleaseSummary{}, fmt.Errorf("%w: command id is required", domain.ErrInvalid)
	}
	return b.service.Apply(ctx, cmd)
}

func WithWave(id string) func(*domain.Command) { return func(c *domain.Command) { c.WaveID = id } }
func WithNode(id string) func(*domain.Command) { return func(c *domain.Command) { c.NodeID = id } }
func WithReason(reason string) func(*domain.Command) {
	return func(c *domain.Command) { c.Reason = reason }
}
