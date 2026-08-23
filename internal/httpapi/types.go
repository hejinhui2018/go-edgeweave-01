package httpapi

import (
	"edgeweave/internal/domain"
	"edgeweave/internal/events"
)

type CreateReleaseRequest struct {
	Plan  domain.ReleasePlan `json:"plan"`
	Actor string             `json:"actor"`
}

type CommandRequest struct {
	CommandID string `json:"command_id"`
	Kind      string `json:"kind"`
	Actor     string `json:"actor"`
	WaveID    string `json:"wave_id"`
	NodeID    string `json:"node_id"`
	Reason    string `json:"reason"`
}

type ReleaseResponse struct {
	Release domain.Release `json:"release"`
}

type SummaryResponse struct {
	Summary domain.ReleaseSummary `json:"summary"`
}

type EventsResponse struct {
	Events []events.Event `json:"events"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
