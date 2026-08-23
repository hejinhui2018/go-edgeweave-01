package domain

import "fmt"

type ReleaseStatus string

const (
	ReleaseDraft       ReleaseStatus = "draft"
	ReleaseQueued      ReleaseStatus = "queued"
	ReleaseRunning     ReleaseStatus = "running"
	ReleasePaused      ReleaseStatus = "paused"
	ReleaseBlocked     ReleaseStatus = "blocked"
	ReleaseSucceeded   ReleaseStatus = "succeeded"
	ReleaseRollingBack ReleaseStatus = "rolling_back"
	ReleaseRolledBack  ReleaseStatus = "rolled_back"
	ReleaseFailed      ReleaseStatus = "failed"
)

type WaveStatus string

const (
	WavePending    WaveStatus = "pending"
	WaveReady      WaveStatus = "ready"
	WaveRunning    WaveStatus = "running"
	WaveBlocked    WaveStatus = "blocked"
	WaveSucceeded  WaveStatus = "succeeded"
	WaveRolledBack WaveStatus = "rolled_back"
)

type NodeStatus string

const (
	NodePending     NodeStatus = "pending"
	NodeDeploying   NodeStatus = "deploying"
	NodeVerifying   NodeStatus = "verifying"
	NodeSucceeded   NodeStatus = "succeeded"
	NodeFailed      NodeStatus = "failed"
	NodeSkipped     NodeStatus = "skipped"
	NodeRollingBack NodeStatus = "rolling_back"
	NodeRolledBack  NodeStatus = "rolled_back"
)

func (s ReleaseStatus) Valid() bool {
	switch s {
	case ReleaseDraft, ReleaseQueued, ReleaseRunning, ReleasePaused, ReleaseBlocked, ReleaseSucceeded, ReleaseRollingBack, ReleaseRolledBack, ReleaseFailed:
		return true
	default:
		return false
	}
}

func (s WaveStatus) Valid() bool {
	switch s {
	case WavePending, WaveReady, WaveRunning, WaveBlocked, WaveSucceeded, WaveRolledBack:
		return true
	default:
		return false
	}
}

func (s NodeStatus) Valid() bool {
	switch s {
	case NodePending, NodeDeploying, NodeVerifying, NodeSucceeded, NodeFailed, NodeSkipped, NodeRollingBack, NodeRolledBack:
		return true
	default:
		return false
	}
}

func (s ReleaseStatus) String() string { return string(s) }
func (s WaveStatus) String() string    { return string(s) }
func (s NodeStatus) String() string    { return string(s) }

func ParseReleaseStatus(v string) (ReleaseStatus, error) {
	s := ReleaseStatus(v)
	if !s.Valid() {
		return "", fmt.Errorf("invalid release status %q", v)
	}
	return s, nil
}

func ParseWaveStatus(v string) (WaveStatus, error) {
	s := WaveStatus(v)
	if !s.Valid() {
		return "", fmt.Errorf("invalid wave status %q", v)
	}
	return s, nil
}

func ParseNodeStatus(v string) (NodeStatus, error) {
	s := NodeStatus(v)
	if !s.Valid() {
		return "", fmt.Errorf("invalid node status %q", v)
	}
	return s, nil
}
