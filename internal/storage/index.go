package storage

import (
	"sync"

	"edgeweave/internal/domain"
)

type ReleaseIndex struct {
	mu    sync.RWMutex
	byApp map[string][]string
}

func NewReleaseIndex() *ReleaseIndex { return &ReleaseIndex{byApp: make(map[string][]string)} }

func (i *ReleaseIndex) Add(r *domain.Release) {
	i.mu.Lock()
	defer i.mu.Unlock()
	for _, id := range i.byApp[r.Application] {
		if id == r.ID {
			return
		}
	}
	i.byApp[r.Application] = append(i.byApp[r.Application], r.ID)
}

func (i *ReleaseIndex) Rebuild(releases map[string]*domain.Release) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.byApp = make(map[string][]string)
	for _, r := range releases {
		i.byApp[r.Application] = append(i.byApp[r.Application], r.ID)
	}
}

func (i *ReleaseIndex) IDs(application string) []string {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return append([]string(nil), i.byApp[application]...)
}
