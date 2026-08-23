package domain

import (
	"sort"
	"strings"
	"time"
)

type ReleaseFilter struct {
	Application string
	Status      ReleaseStatus
	Since       time.Time
}

func FilterReleases(releases []*Release, filter ReleaseFilter) []*Release {
	result := make([]*Release, 0, len(releases))
	for _, release := range releases {
		if release == nil {
			continue
		}
		if filter.Application != "" && !strings.EqualFold(release.Application, filter.Application) {
			continue
		}
		if filter.Status != "" && release.Status != filter.Status {
			continue
		}
		if !filter.Since.IsZero() && release.UpdatedAt.Before(filter.Since) {
			continue
		}
		result = append(result, release)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].UpdatedAt.Equal(result[j].UpdatedAt) {
			return result[i].ID < result[j].ID
		}
		return result[i].UpdatedAt.After(result[j].UpdatedAt)
	})
	return result
}

func (r *Release) IsTerminal() bool {
	switch r.Status {
	case ReleaseSucceeded, ReleaseRolledBack, ReleaseFailed:
		return true
	default:
		return false
	}
}

func (w *Wave) IsTerminal() bool {
	return w.Status == WaveSucceeded || w.Status == WaveRolledBack
}

func (n *Node) IsTerminal() bool {
	switch n.Status {
	case NodeSucceeded, NodeSkipped, NodeRolledBack, NodeFailed:
		return true
	default:
		return false
	}
}
