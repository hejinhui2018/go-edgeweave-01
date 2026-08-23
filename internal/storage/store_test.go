package storage

import (
	"path/filepath"
	"testing"
	"time"

	"edgeweave/internal/domain"
	"edgeweave/internal/events"
)

func TestStoreRoundTripAndChecksum(t *testing.T) {
	root := t.TempDir()
	store := New(filepath.Join(root, "data"))
	release := &domain.Release{ID: "r-1", Application: "a", Version: "v", Status: domain.ReleaseDraft, WaveSize: 1, Idempotency: map[string]string{"k": "r-1"}, Waves: []domain.Wave{{ID: "w", Ordinal: 1, Status: domain.WavePending, Nodes: []domain.Node{{ID: "n", Status: domain.NodePending}}}}}
	journal := []events.Event{{Sequence: 1, ID: "e", ReleaseID: "r-1", Kind: events.ReleaseCreated, At: time.Now().UTC()}}
	if err := store.Save(domain.Snapshot{Releases: map[string]*domain.Release{"r-1": release}, Sequence: 1}, journal); err != nil {
		t.Fatal(err)
	}
	snapshot, got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Releases["r-1"].ID != "r-1" || len(got) != 1 {
		t.Fatalf("round trip failed: %+v %+v", snapshot, got)
	}
}

func TestStoreRejectsCorruptSnapshot(t *testing.T) {
	root := t.TempDir()
	store := New(filepath.Join(root, "data"))
	if err := store.Ensure(); err != nil {
		t.Fatal(err)
	}
	if err := osWrite(store.snapshot, []byte(`{"schema_version":1,"checksum":"bad","payload":{}}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Load(); err == nil {
		t.Fatal("expected corrupt snapshot error")
	}
}

var osWrite = func(path string, data []byte) error {
	return writeFile(path, data)
}
