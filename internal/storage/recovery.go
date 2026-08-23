package storage

import (
	"fmt"
	"time"

	"edgeweave/internal/domain"
	"edgeweave/internal/events"
)

type Recovery struct {
	Store *Store
}

func (r Recovery) Restore() (domain.Snapshot, *events.Journal, error) {
	if r.Store == nil {
		return domain.Snapshot{}, nil, fmt.Errorf("recovery store is nil")
	}
	snapshot, persistedEvents, err := r.Store.Load()
	if err != nil {
		return domain.Snapshot{}, nil, err
	}
	journal := events.NewJournal()
	journal.Replace(persistedEvents, checkpointSequence(snapshot))
	if snapshot.Releases == nil {
		snapshot.Releases = make(map[string]*domain.Release)
	}
	return snapshot, journal, nil
}

func checkpointSequence(snapshot domain.Snapshot) uint64 {
	return snapshot.Sequence
}

func (r Recovery) Checkpoint(snapshot domain.Snapshot, journal *events.Journal) error {
	if journal == nil {
		return fmt.Errorf("journal is nil")
	}
	snapshot.Sequence = journal.LastSequence()
	snapshot.WrittenAt = time.Now().UTC()
	return r.Store.Save(snapshot, journal.All())
}
