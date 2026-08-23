package domain

import "testing"

func TestReleaseTransitions(t *testing.T) {
	cases := []struct {
		from, to ReleaseStatus
		ok       bool
	}{
		{ReleaseDraft, ReleaseQueued, true},
		{ReleaseQueued, ReleaseRunning, true},
		{ReleaseRunning, ReleaseSucceeded, true},
		{ReleaseSucceeded, ReleasePaused, false},
	}
	for _, tc := range cases {
		if got := CanReleaseTransition(tc.from, tc.to); got != tc.ok {
			t.Fatalf("%s -> %s: got %v want %v", tc.from, tc.to, got, tc.ok)
		}
	}
}

func TestPlanValidationRejectsDuplicateNodes(t *testing.T) {
	plan := ReleasePlan{Application: "a", Version: "v", WaveSize: 1, Nodes: []NodeInput{{Name: "n", Region: "r"}, {Name: "n", Region: "r"}}}
	if err := plan.Validate(); err == nil {
		t.Fatal("expected duplicate node error")
	}
}

func TestSummaryCountsCompletedAndFailedNodes(t *testing.T) {
	r := &Release{ID: "r", Application: "a", Version: "v", Status: ReleaseRunning, Waves: []Wave{{Status: WaveSucceeded, Nodes: []Node{{Status: NodeSucceeded}, {Status: NodeSkipped}}}, {Status: WaveBlocked, Nodes: []Node{{Status: NodeFailed}}}}}
	s := Summarize(r)
	if s.CompletedWaves != 1 || s.CompletedNodes != 2 || s.FailedNodes != 1 {
		t.Fatalf("unexpected summary: %+v", s)
	}
}
