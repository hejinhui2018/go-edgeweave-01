package workflow

import (
	"fmt"
	"strings"
	"time"

	"edgeweave/internal/domain"
	"edgeweave/internal/events"
)

type ReleaseReport struct {
	Summary       domain.ReleaseSummary `json:"summary"`
	CurrentWave   string                `json:"current_wave,omitempty"`
	FailedNodeIDs []string              `json:"failed_node_ids,omitempty"`
	EventKinds    map[string]int        `json:"event_kinds"`
	LastEvent     *events.Event         `json:"last_event,omitempty"`
}

func (s *Service) Report(id string) (ReleaseReport, error) {
	r, err := s.Get(id)
	if err != nil {
		return ReleaseReport{}, err
	}
	entries, err := s.Events(id, 0)
	if err != nil {
		return ReleaseReport{}, err
	}
	report := ReleaseReport{Summary: domain.Summarize(&r), EventKinds: events.Kinds(entries)}
	for wi := range r.Waves {
		if !r.Waves[wi].IsTerminal() {
			report.CurrentWave = r.Waves[wi].ID
			for _, node := range r.Waves[wi].Nodes {
				if node.Status == domain.NodeFailed {
					report.FailedNodeIDs = append(report.FailedNodeIDs, node.ID)
				}
			}
			break
		}
	}
	if last, ok := events.Last(entries); ok {
		report.LastEvent = &last
	}
	return report, nil
}

func (r ReleaseReport) Text() string {
	var parts []string
	parts = append(parts, fmt.Sprintf("发布 %s 状态=%s", r.Summary.ID, r.Summary.Status))
	parts = append(parts, fmt.Sprintf("波次=%d/%d 节点=%d 失败=%d", r.Summary.CompletedWaves, r.Summary.WaveCount, r.Summary.CompletedNodes, r.Summary.FailedNodes))
	if r.CurrentWave != "" {
		parts = append(parts, "当前波次="+r.CurrentWave)
	}
	if len(r.FailedNodeIDs) > 0 {
		parts = append(parts, "失败节点="+strings.Join(r.FailedNodeIDs, ","))
	}
	return strings.Join(parts, "；")
}

func Freshness(report ReleaseReport, now time.Time) time.Duration {
	if report.LastEvent == nil {
		return 0
	}
	return now.Sub(report.LastEvent.At)
}
