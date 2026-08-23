package workflow

import (
	"fmt"
	"time"

	"edgeweave/internal/domain"
)

func BuildRelease(id string, plan domain.ReleasePlan, now time.Time) (*domain.Release, error) {
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	release := &domain.Release{
		ID: id, Application: plan.Application, Version: plan.Version, HealthPolicy: plan.HealthPolicy,
		Status: domain.ReleaseDraft, WaveSize: plan.WaveSize, Idempotency: make(map[string]string),
		CreatedAt: now, UpdatedAt: now,
		Waves: make([]domain.Wave, 0, (len(plan.Nodes)+plan.WaveSize-1)/plan.WaveSize),
	}
	for start, ordinal := 0, 1; start < len(plan.Nodes); start, ordinal = start+plan.WaveSize, ordinal+1 {
		end := start + plan.WaveSize
		if end > len(plan.Nodes) {
			end = len(plan.Nodes)
		}
		wave := domain.Wave{ID: fmt.Sprintf("%s-wave-%02d", id, ordinal), Ordinal: ordinal, Status: domain.WavePending}
		for idx, input := range plan.Nodes[start:end] {
			wave.Nodes = append(wave.Nodes, domain.Node{
				ID: fmt.Sprintf("%s-node-%02d-%02d", id, ordinal, idx+1), Name: input.Name, Region: input.Region,
				Optional: input.Optional, Status: domain.NodePending, UpdatedAt: now,
			})
		}
		release.Waves = append(release.Waves, wave)
	}
	if err := domain.ValidateRelease(release); err != nil {
		return nil, err
	}
	return release, nil
}
