package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"edgeweave/internal/domain"
	"edgeweave/internal/events"
)

type Store struct {
	mu       sync.Mutex
	root     string
	snapshot string
	journal  string
}

type persisted struct {
	Snapshot domain.Snapshot `json:"snapshot"`
	Events   []events.Event  `json:"events"`
}

func New(root string) *Store {
	return &Store{root: root, snapshot: filepath.Join(root, "snapshot.json"), journal: filepath.Join(root, "events.json")}
}

func (s *Store) Root() string { return s.root }

func (s *Store) Ensure() error {
	return os.MkdirAll(s.root, 0o755)
}

func (s *Store) Save(snapshot domain.Snapshot, journal []events.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.Ensure(); err != nil {
		return err
	}
	snapshot.SchemaVersion = domain.CurrentSchemaVersion
	snapshot.WrittenAt = time.Now().UTC()
	data, err := encodeEnvelope(domain.CurrentSchemaVersion, persisted{Snapshot: snapshot, Events: journal})
	if err != nil {
		return err
	}
	tmp := s.snapshot + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.snapshot); err != nil {
		return err
	}
	return nil
}

func (s *Store) Load() (domain.Snapshot, []events.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.snapshot)
	if os.IsNotExist(err) {
		return domain.Snapshot{SchemaVersion: domain.CurrentSchemaVersion, Releases: map[string]*domain.Release{}}, nil, nil
	}
	if err != nil {
		return domain.Snapshot{}, nil, err
	}
	var value persisted
	if err := decodeEnvelope(data, domain.CurrentSchemaVersion, &value); err != nil {
		return domain.Snapshot{}, nil, err
	}
	if value.Snapshot.Releases == nil {
		value.Snapshot.Releases = make(map[string]*domain.Release)
	}
	if value.Snapshot.SchemaVersion != domain.CurrentSchemaVersion {
		return domain.Snapshot{}, nil, fmt.Errorf("%w: %d", ErrVersion, value.Snapshot.SchemaVersion)
	}
	for _, release := range value.Snapshot.Releases {
		if err := domain.ValidateRelease(release); err != nil {
			return domain.Snapshot{}, nil, err
		}
	}
	return value.Snapshot, value.Events, nil
}

func (s *Store) ExportJSON() ([]byte, error) {
	snapshot, journal, err := s.Load()
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(persisted{Snapshot: snapshot, Events: journal}, "", "  ")
}
