package notes

import "github.com/zerdaks/open-book/internal/model"

// PartsOf returns the events that are part of the event, earliest first. The
// event is the name of its file, such as "tower-of-babel".
func (n *Notes) PartsOf(event string) []model.Link {
	var parts []model.Link

	for name, other := range n.Events {
		if other.PartOf.Note == event {
			parts = append(parts, model.Link{Note: name})
		}
	}

	return n.earliestEventFirst(parts)
}

// EventsFollowing returns the events that follow the event, earliest first.
func (n *Notes) EventsFollowing(event string) []model.Link {
	var events []model.Link

	for name, other := range n.Events {
		if other.Follows.Note == event {
			events = append(events, model.Link{Note: name})
		}
	}

	return n.earliestEventFirst(events)
}

// PeriodsFollowing returns the periods that follow the period, earliest first.
func (n *Notes) PeriodsFollowing(period string) []model.Link {
	var periods []model.Link

	for name, other := range n.Periods {
		if other.Follows.Note == period {
			periods = append(periods, model.Link{Note: name})
		}
	}

	return n.earliestPeriodFirst(periods)
}

// EventsIn returns the events in the period, earliest first.
func (n *Notes) EventsIn(period string) []model.Link {
	var events []model.Link

	for name, event := range n.Events {
		if event.TimePeriod.Note == period {
			events = append(events, model.Link{Note: name})
		}
	}

	return n.earliestEventFirst(events)
}
