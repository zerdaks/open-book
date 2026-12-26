package notes

import (
	"cmp"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
)

// EventsInOrder returns every event by year, then first verse, then file name.
// In the same year, an event comes after the one it follows.
func (n *Notes) EventsInOrder() []model.Link {
	if n.eventOrder == nil {
		n.eventOrder = n.sortedEvents()
	}

	return n.eventOrder
}

func (n *Notes) sortedEvents() []model.Link {
	events := make([]model.Link, 0, len(n.Events))
	for name := range n.Events {
		events = append(events, model.Link{Note: name})
	}

	slices.SortFunc(events, func(a, b model.Link) int {
		eventA, eventB := n.Events[a.Note], n.Events[b.Note]

		return cmp.Or(
			compareYears(eventA.Year(), eventB.Year()),
			compareVerses(firstVerse(eventA.Verses), firstVerse(eventB.Verses)),
			cmp.Compare(a.Note, b.Note),
		)
	})

	return afterFollowed(events, func(name string) string {
		event := n.Events[name]
		if event.Year() == 0 || event.Year() != n.Events[event.Follows.Note].Year() {
			return ""
		}

		return event.Follows.Note
	})
}

// PeriodsInOrder returns every period by year, then file name. In the same
// year, a period comes after the one it follows.
func (n *Notes) PeriodsInOrder() []model.Link {
	if n.periodOrder == nil {
		n.periodOrder = n.sortedPeriods()
	}

	return n.periodOrder
}

func (n *Notes) sortedPeriods() []model.Link {
	periods := make([]model.Link, 0, len(n.Periods))
	for name := range n.Periods {
		periods = append(periods, model.Link{Note: name})
	}

	slices.SortFunc(periods, func(a, b model.Link) int {
		return cmp.Or(
			compareYears(n.Periods[a.Note].Year(), n.Periods[b.Note].Year()),
			cmp.Compare(a.Note, b.Note),
		)
	})

	return afterFollowed(periods, func(name string) string {
		period := n.Periods[name]
		if period.Year() == 0 || period.Year() != n.Periods[period.Follows.Note].Year() {
			return ""
		}

		return period.Follows.Note
	})
}

// afterFollowed puts the one that each link follows, or "" for none, before it.
func afterFollowed(links []model.Link, followed func(string) string) []model.Link {
	ordered := make([]model.Link, 0, len(links))
	seen := map[string]bool{}

	for _, link := range links {
		var line []model.Link // the link, the one it follows, and so on

		for name := link.Note; name != "" && !seen[name]; name = followed(name) {
			seen[name] = true
			line = append(line, model.Link{Note: name})
		}

		slices.Reverse(line)
		ordered = append(ordered, line...)
	}

	return ordered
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

// earliestEventFirst puts the events in the order of EventsInOrder.
func (n *Notes) earliestEventFirst(events []model.Link) []model.Link {
	return inOrderOf(n.EventsInOrder(), events)
}

// earliestPeriodFirst puts the periods in the order of PeriodsInOrder.
func (n *Notes) earliestPeriodFirst(periods []model.Link) []model.Link {
	return inOrderOf(n.PeriodsInOrder(), periods)
}

func inOrderOf(order, links []model.Link) []model.Link {
	wanted := map[string]bool{}
	for _, link := range links {
		wanted[link.Note] = true
	}

	ordered := make([]model.Link, 0, len(links))

	for _, link := range order {
		if wanted[link.Note] {
			ordered = append(ordered, link)
		}
	}

	return ordered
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
