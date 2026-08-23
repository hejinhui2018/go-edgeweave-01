package events

import "time"

type Event struct {
	Sequence  uint64         `json:"sequence"`
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	ReleaseID string         `json:"release_id"`
	WaveID    string         `json:"wave_id,omitempty"`
	NodeID    string         `json:"node_id,omitempty"`
	Actor     string         `json:"actor"`
	Message   string         `json:"message"`
	Data      map[string]any `json:"data,omitempty"`
	At        time.Time      `json:"at"`
}

const (
	ReleaseCreated  = "release.created"
	ReleaseQueued   = "release.queued"
	ReleaseStarted  = "release.started"
	ReleasePaused   = "release.paused"
	ReleaseResumed  = "release.resumed"
	ReleaseBlocked  = "release.blocked"
	ReleaseDone     = "release.done"
	WaveReady       = "wave.ready"
	WaveStarted     = "wave.started"
	WaveDone        = "wave.done"
	NodeDeployed    = "node.deployed"
	NodeVerified    = "node.verified"
	NodeFailed      = "node.failed"
	NodeRetried     = "node.retried"
	NodeSkipped     = "node.skipped"
	ReleaseRollback = "release.rollback"
	SnapshotLoaded  = "snapshot.loaded"
)
