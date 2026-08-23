package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Manifest struct {
	Format      string    `json:"format"`
	Schema      uint64    `json:"schema"`
	CreatedAt   time.Time `json:"created_at"`
	LastWritten time.Time `json:"last_written"`
}

func (s *Store) WriteManifest(now time.Time) error {
	if err := s.Ensure(); err != nil {
		return err
	}
	manifest := Manifest{Format: "edgeweave.snapshot", Schema: 1, CreatedAt: now.UTC(), LastWritten: now.UTC()}
	path := filepath.Join(s.root, "manifest.json")
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *Store) ReadManifest() (Manifest, error) {
	data, err := os.ReadFile(filepath.Join(s.root, "manifest.json"))
	if err != nil {
		return Manifest{}, err
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("manifest decode: %w", err)
	}
	if manifest.Format != "edgeweave.snapshot" || manifest.Schema != 1 {
		return Manifest{}, fmt.Errorf("%w: manifest", ErrVersion)
	}
	return manifest, nil
}
