package events

import (
	"sort"
	"sync"
	"time"
)

type Journal struct {
	mu     sync.RWMutex
	next   uint64
	events []Event
}

func NewJournal() *Journal { return &Journal{events: make([]Event, 0)} }

func (j *Journal) Append(event Event) Event {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.next++
	event.Sequence = j.next
	if event.At.IsZero() {
		event.At = time.Now().UTC()
	}
	j.events = append(j.events, event)
	return event
}

func (j *Journal) Replace(events []Event, next uint64) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.events = append([]Event(nil), events...)
	j.next = next
}

func (j *Journal) All() []Event {
	j.mu.RLock()
	defer j.mu.RUnlock()
	out := append([]Event(nil), j.events...)
	sort.Slice(out, func(i, k int) bool { return out[i].Sequence < out[k].Sequence })
	return out
}

func (j *Journal) Since(sequence uint64) []Event {
	j.mu.RLock()
	defer j.mu.RUnlock()
	var out []Event
	for _, event := range j.events {
		if event.Sequence > sequence {
			out = append(out, event)
		}
	}
	return out
}

func (j *Journal) LastSequence() uint64 {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.next
}
