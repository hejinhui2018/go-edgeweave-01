package workflow

import (
	"sort"

	"edgeweave/internal/events"
)

func SortEvents(input []events.Event) []events.Event {
	out := append([]events.Event(nil), input...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Sequence == out[j].Sequence {
			return out[i].At.Before(out[j].At)
		}
		return out[i].Sequence < out[j].Sequence
	})
	return out
}
