package domain

import "time"

type Command struct {
	ID        string
	Kind      string
	Actor     string
	ReleaseID string
	WaveID    string
	NodeID    string
	At        time.Time
	Reason    string
}

const (
	CommandQueue     = "queue"
	CommandStart     = "start"
	CommandPause     = "pause"
	CommandResume    = "resume"
	CommandRetryNode = "retry_node"
	CommandSkipNode  = "skip_node"
	CommandRollback  = "rollback"
	CommandAdvance   = "advance"
)

func (c Command) IsValid() bool {
	return c.ID != "" && c.Kind != "" && c.Actor != "" && c.ReleaseID != ""
}
