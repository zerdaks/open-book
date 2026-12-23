package notes

import (
	"cmp"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
)

// EventsInOrder returns every event, earliest first.
func (n *Notes) EventsInOrder() []model.Link {
	events := make([]model.Link, 0, len(n.Events))
	for name := range n.Events {
		events = append(events, model.Link{Note: name})
	}

	return n.earliestEventFirst(events)
}

// PeriodsInOrder returns every period, earliest first.
func (n *Notes) PeriodsInOrder() []model.Link {
	periods := make([]model.Link, 0, len(n.Periods))
	for name := range n.Periods {
		periods = append(periods, model.Link{Note: name})
	}

	return n.earliestPeriodFirst(periods)
}

// EventsOf returns the events that a person or group took part in, earliest
// first.
func (n *Notes) EventsOf(note string) []model.Link {
	var events []model.Link

	for name, event := range n.Events {
		for _, participant := range event.Participant {
			if participant.Note == note {
				events = append(events, model.Link{Note: name})
			}
		}
	}

	return n.earliestEventFirst(events)
}

// PeriodsOf returns the periods that a person or group took part in, earliest
// first.
func (n *Notes) PeriodsOf(note string) []model.Link {
	var periods []model.Link

	for name, period := range n.Periods {
		for _, participant := range period.Participant {
			if participant.Note == note {
				periods = append(periods, model.Link{Note: name})
			}
		}
	}

	return n.earliestPeriodFirst(periods)
}

// earliestEventFirst sorts by year, then first verse, then file name.
func (n *Notes) earliestEventFirst(events []model.Link) []model.Link {
	slices.SortFunc(events, func(a, b model.Link) int {
		eventA, eventB := n.Events[a.Note], n.Events[b.Note]

		return cmp.Or(
			compareYears(eventA.Year(), eventB.Year()),
			compareVerses(firstVerse(eventA.Verses), firstVerse(eventB.Verses)),
			cmp.Compare(a.Note, b.Note),
		)
	})

	return events
}

// earliestPeriodFirst sorts by year, then file name.
func (n *Notes) earliestPeriodFirst(periods []model.Link) []model.Link {
	slices.SortFunc(periods, func(a, b model.Link) int {
		return cmp.Or(
			compareYears(n.Periods[a.Note].Year(), n.Periods[b.Note].Year()),
			cmp.Compare(a.Note, b.Note),
		)
	})

	return periods
}

// compareYears puts no year last.
func compareYears(a, b model.Year) int {
	switch {
	case a == b:
		return 0
	case a == 0:
		return 1
	case b == 0:
		return -1
	default:
		return cmp.Compare(a, b)
	}
}
