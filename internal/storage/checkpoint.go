package storage

import (
	"fmt"
	"sync"
	"time"
)

type Checkpoint struct {
	ReleaseID string    `json:"release_id"`
	Revision  uint64    `json:"revision"`
	Sequence  uint64    `json:"sequence"`
	At        time.Time `json:"at"`
}

type Checkpoints struct {
	mu    sync.RWMutex
	items map[string]Checkpoint
}

func NewCheckpoints() *Checkpoints { return &Checkpoints{items: make(map[string]Checkpoint)} }

func (c *Checkpoints) Put(cp Checkpoint) error {
	if cp.ReleaseID == "" {
		return fmt.Errorf("checkpoint release id is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[cp.ReleaseID] = cp
	return nil
}

func (c *Checkpoints) Get(id string) (Checkpoint, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cp, ok := c.items[id]
	return cp, ok
}

func (c *Checkpoints) All() []Checkpoint {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Checkpoint, 0, len(c.items))
	for _, cp := range c.items {
		out = append(out, cp)
	}
	return out
}
