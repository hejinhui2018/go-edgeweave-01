package workflow

import (
	"sync"
	"time"
)

type CommandRecord struct {
	ID        string
	ReleaseID string
	Kind      string
	AppliedAt time.Time
}

type CommandLedger struct {
	mu      sync.RWMutex
	records map[string]CommandRecord
}

func NewCommandLedger() *CommandLedger {
	return &CommandLedger{records: make(map[string]CommandRecord)}
}

func (l *CommandLedger) Record(record CommandRecord) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, exists := l.records[record.ID]; exists {
		return false
	}
	l.records[record.ID] = record
	return true
}

func (l *CommandLedger) Get(id string) (CommandRecord, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	r, ok := l.records[id]
	return r, ok
}
