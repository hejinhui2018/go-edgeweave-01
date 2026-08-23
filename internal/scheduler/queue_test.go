package scheduler

import "testing"

func TestQueuePrioritizesAndDeduplicates(t *testing.T) {
	q := NewQueue()
	if !q.Enqueue("low", 1) || !q.Enqueue("high", 10) || q.Enqueue("high", 2) {
		t.Fatal("unexpected enqueue result")
	}
	item, ok := q.Dequeue()
	if !ok || item.ReleaseID != "high" {
		t.Fatalf("unexpected first item: %+v %v", item, ok)
	}
}
