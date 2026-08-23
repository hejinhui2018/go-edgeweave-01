package domain

import (
	"fmt"
	"strings"
	"time"
)

func (p ReleasePlan) Validate() error {
	if strings.TrimSpace(p.Application) == "" {
		return fmt.Errorf("%w: application is required", ErrInvalid)
	}
	if strings.TrimSpace(p.Version) == "" {
		return fmt.Errorf("%w: version is required", ErrInvalid)
	}
	if len(p.Nodes) == 0 {
		return fmt.Errorf("%w: at least one node is required", ErrInvalid)
	}
	if p.WaveSize <= 0 || p.WaveSize > len(p.Nodes) {
		return fmt.Errorf("%w: wave size must be between 1 and node count", ErrInvalid)
	}
	if p.HealthPolicy.Timeout <= 0 {
		p.HealthPolicy.Timeout = 30 * time.Second
	}
	seen := make(map[string]struct{}, len(p.Nodes))
	for _, node := range p.Nodes {
		if strings.TrimSpace(node.Name) == "" || strings.TrimSpace(node.Region) == "" {
			return fmt.Errorf("%w: node name and region are required", ErrInvalid)
		}
		if _, ok := seen[node.Name]; ok {
			return fmt.Errorf("%w: duplicate node %q", ErrInvalid, node.Name)
		}
		seen[node.Name] = struct{}{}
	}
	return nil
}

func ValidateRelease(r *Release) error {
	if r == nil {
		return fmt.Errorf("%w: release is nil", ErrInvalid)
	}
	if r.ID == "" || r.Application == "" || r.Version == "" {
		return fmt.Errorf("%w: release identity is incomplete", ErrInvalid)
	}
	if !r.Status.Valid() || r.WaveSize <= 0 || len(r.Waves) == 0 {
		return fmt.Errorf("%w: release state is incomplete", ErrInvalid)
	}
	if r.Idempotency == nil {
		return fmt.Errorf("%w: idempotency index is missing", ErrInvalid)
	}
	for i := range r.Waves {
		w := &r.Waves[i]
		if w.Ordinal != i+1 || !w.Status.Valid() || len(w.Nodes) == 0 {
			return fmt.Errorf("%w: invalid wave %s", ErrInvalid, w.ID)
		}
		for j := range w.Nodes {
			if w.Nodes[j].ID == "" || !w.Nodes[j].Status.Valid() {
				return fmt.Errorf("%w: invalid node in wave %s", ErrInvalid, w.ID)
			}
		}
	}
	return nil
}
