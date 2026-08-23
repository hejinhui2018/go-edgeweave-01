package domain

func Summarize(r *Release) ReleaseSummary {
	s := ReleaseSummary{ID: r.ID, Application: r.Application, Version: r.Version, Status: r.Status, WaveCount: len(r.Waves), Revision: r.Revision, LastError: r.LastError}
	for _, w := range r.Waves {
		if w.Status == WaveSucceeded {
			s.CompletedWaves++
		}
		for _, n := range w.Nodes {
			if n.Status == NodeSucceeded || n.Status == NodeSkipped {
				s.CompletedNodes++
			}
			if n.Status == NodeFailed {
				s.FailedNodes++
			}
		}
	}
	return s
}

func (r *Release) FindWave(id string) (*Wave, bool) {
	for i := range r.Waves {
		if r.Waves[i].ID == id {
			return &r.Waves[i], true
		}
	}
	return nil, false
}

func (w *Wave) FindNode(id string) (*Node, bool) {
	for i := range w.Nodes {
		if w.Nodes[i].ID == id {
			return &w.Nodes[i], true
		}
	}
	return nil, false
}
