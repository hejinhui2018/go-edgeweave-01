package domain

import "time"

const CurrentSchemaVersion = 1

type Release struct {
	ID           string            `json:"id"`
	Application  string            `json:"application"`
	Version      string            `json:"version"`
	HealthPolicy HealthPolicy      `json:"health_policy"`
	Status       ReleaseStatus     `json:"status"`
	WaveSize     int               `json:"wave_size"`
	Waves        []Wave            `json:"waves"`
	Events       []EventRef        `json:"events"`
	Idempotency  map[string]string `json:"idempotency"`
	Revision     uint64            `json:"revision"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	LastError    string            `json:"last_error,omitempty"`
}

type HealthPolicy struct {
	RequiredChecks []string      `json:"required_checks"`
	Timeout        time.Duration `json:"timeout"`
	AllowSkip      bool          `json:"allow_skip"`
}

type Wave struct {
	ID        string     `json:"id"`
	Ordinal   int        `json:"ordinal"`
	Status    WaveStatus `json:"status"`
	Nodes     []Node     `json:"nodes"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	EndedAt   *time.Time `json:"ended_at,omitempty"`
}

type Node struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Region      string     `json:"region"`
	Optional    bool       `json:"optional"`
	Status      NodeStatus `json:"status"`
	Attempts    int        `json:"attempts"`
	LastMessage string     `json:"last_message,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type EventRef struct {
	Sequence uint64    `json:"sequence"`
	Kind     string    `json:"kind"`
	At       time.Time `json:"at"`
}

type Snapshot struct {
	SchemaVersion uint64              `json:"schema_version"`
	Sequence      uint64              `json:"sequence"`
	Releases      map[string]*Release `json:"releases"`
	WrittenAt     time.Time           `json:"written_at"`
}

type ReleasePlan struct {
	Application  string       `json:"application"`
	Version      string       `json:"version"`
	Nodes        []NodeInput  `json:"nodes"`
	WaveSize     int          `json:"wave_size"`
	HealthPolicy HealthPolicy `json:"health_policy"`
}

type NodeInput struct {
	Name     string `json:"name"`
	Region   string `json:"region"`
	Optional bool   `json:"optional"`
}

type ReleaseSummary struct {
	ID             string        `json:"id"`
	Application    string        `json:"application"`
	Version        string        `json:"version"`
	Status         ReleaseStatus `json:"status"`
	WaveCount      int           `json:"wave_count"`
	CompletedWaves int           `json:"completed_waves"`
	CompletedNodes int           `json:"completed_nodes"`
	FailedNodes    int           `json:"failed_nodes"`
	Revision       uint64        `json:"revision"`
	LastError      string        `json:"last_error,omitempty"`
}
