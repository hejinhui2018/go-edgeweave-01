package events

import (
	"sort"
	"time"
)

type Filter struct {
	ReleaseID string
	Kind      string
	Actor     string
	After     time.Time
}

func FilterEvents(input []Event, filter Filter) []Event {
	out := make([]Event, 0, len(input))
	for _, event := range input {
		if filter.ReleaseID != "" && event.ReleaseID != filter.ReleaseID {
			continue
		}
		if filter.Kind != "" && event.Kind != filter.Kind {
			continue
		}
		if filter.Actor != "" && event.Actor != filter.Actor {
			continue
		}
		if !filter.After.IsZero() && !event.At.After(filter.After) {
			continue
		}
		out = append(out, event)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Sequence < out[j].Sequence })
	return out
}

func Kinds(events []Event) map[string]int {
	counts := make(map[string]int)
	for _, event := range events {
		counts[event.Kind]++
	}
	return counts
}

func Last(events []Event) (Event, bool) {
	if len(events) == 0 {
		return Event{}, false
	}
	last := events[0]
	for _, event := range events[1:] {
		if event.Sequence > last.Sequence {
			last = event
		}
	}
	return last, true
}
