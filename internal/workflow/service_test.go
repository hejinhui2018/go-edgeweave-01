package workflow

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"edgeweave/internal/domain"
	"edgeweave/internal/storage"
)

func testPlan() domain.ReleasePlan {
	return domain.ReleasePlan{Application: "edge-agent", Version: "v1", WaveSize: 1, Nodes: []domain.NodeInput{{Name: "n1", Region: "north"}, {Name: "n2", Region: "east"}}, HealthPolicy: domain.HealthPolicy{Timeout: time.Second}}
}

func TestServiceAdvancesWavesAndRestores(t *testing.T) {
	store := storage.New(filepath.Join(t.TempDir(), "data"))
	s, err := NewService(store, Simulator{})
	if err != nil {
		t.Fatal(err)
	}
	summary, err := s.Create(testPlan(), "tester", "create-1")
	if err != nil {
		t.Fatal(err)
	}
	bus := NewCommandBus(s)
	for _, item := range []struct{ id, kind string }{{"q", domain.CommandQueue}, {"a1", domain.CommandAdvance}, {"a2", domain.CommandAdvance}} {
		if _, err := bus.Dispatch(context.Background(), item.id, summary.ID, item.kind, "tester"); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Get(summary.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ReleaseSucceeded {
		t.Fatalf("status=%s", got.Status)
	}
	restarted, err := NewService(store, Simulator{})
	if err != nil {
		t.Fatal(err)
	}
	restored, err := restarted.Get(summary.ID)
	if err != nil || restored.Status != domain.ReleaseSucceeded {
		t.Fatalf("restore failed: %v %+v", err, restored)
	}
}

func TestServiceIdempotentCreate(t *testing.T) {
	s, err := NewService(storage.New(filepath.Join(t.TempDir(), "data")), Simulator{})
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Create(testPlan(), "tester", "same")
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Create(testPlan(), "tester", "same")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID {
		t.Fatalf("idempotency mismatch: %s %s", a.ID, b.ID)
	}
}
