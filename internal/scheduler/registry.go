package scheduler

import (
	"sync"
	"time"
)

type Lease struct {
	ReleaseID string
	WorkerID  string
	Acquired  time.Time
	Expires   time.Time
}

type Registry struct {
	mu     sync.Mutex
	leases map[string]Lease
	ttl    time.Duration
}

func NewRegistry(ttl time.Duration) *Registry {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return &Registry{leases: make(map[string]Lease), ttl: ttl}
}

func (r *Registry) Acquire(releaseID, workerID string, now time.Time) (Lease, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if current, ok := r.leases[releaseID]; ok && current.Expires.After(now) && current.WorkerID != workerID {
		return Lease{}, false
	}
	lease := Lease{ReleaseID: releaseID, WorkerID: workerID, Acquired: now, Expires: now.Add(r.ttl)}
	r.leases[releaseID] = lease
	return lease, true
}

func (r *Registry) Renew(releaseID, workerID string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	lease, ok := r.leases[releaseID]
	if !ok || lease.WorkerID != workerID || !lease.Expires.After(now) {
		return false
	}
	lease.Expires = now.Add(r.ttl)
	r.leases[releaseID] = lease
	return true
}

func (r *Registry) Release(releaseID, workerID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	lease, ok := r.leases[releaseID]
	if !ok || lease.WorkerID != workerID {
		return false
	}
	delete(r.leases, releaseID)
	return true
}

func (r *Registry) Active(now time.Time) []Lease {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Lease, 0, len(r.leases))
	for id, lease := range r.leases {
		if lease.Expires.After(now) {
			out = append(out, lease)
			continue
		}
		delete(r.leases, id)
	}
	return out
}
