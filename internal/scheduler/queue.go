package scheduler

import (
	"container/heap"
	"sync"
	"time"
)

type Item struct {
	ReleaseID string
	Priority  int
	Enqueued  time.Time
	index     int
}

type priorityQueue []*Item

func (p priorityQueue) Len() int { return len(p) }
func (p priorityQueue) Less(i, j int) bool {
	if p[i].Priority == p[j].Priority {
		return p[i].Enqueued.Before(p[j].Enqueued)
	}
	return p[i].Priority > p[j].Priority
}
func (p priorityQueue) Swap(i, j int) { p[i], p[j] = p[j], p[i]; p[i].index = i; p[j].index = j }
func (p *priorityQueue) Push(x any)   { item := x.(*Item); item.index = len(*p); *p = append(*p, item) }
func (p *priorityQueue) Pop() any {
	old := *p
	n := len(old)
	item := old[n-1]
	*p = old[:n-1]
	return item
}

type Queue struct {
	mu      sync.Mutex
	changed chan struct{}
	items   priorityQueue
	seen    map[string]struct{}
}

func NewQueue() *Queue {
	q := &Queue{changed: make(chan struct{}, 1), seen: make(map[string]struct{})}
	heap.Init(&q.items)
	return q
}

func (q *Queue) Enqueue(releaseID string, priority int) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, exists := q.seen[releaseID]; exists {
		return false
	}
	q.seen[releaseID] = struct{}{}
	heap.Push(&q.items, &Item{ReleaseID: releaseID, Priority: priority, Enqueued: time.Now().UTC()})
	select {
	case q.changed <- struct{}{}:
	default:
	}
	return true
}

func (q *Queue) Dequeue() (*Item, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.items.Len() == 0 {
		return nil, false
	}
	item := heap.Pop(&q.items).(*Item)
	delete(q.seen, item.ReleaseID)
	return item, true
}

func (q *Queue) Notify() <-chan struct{} { return q.changed }
func (q *Queue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.items.Len()
}
