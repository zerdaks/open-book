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

// Passage is a run of verses that an event covers.
type Passage struct {
	Event  model.Link
	Verses model.Link // such as "Genesis 11:1–9"
}

// EventsBeside returns the passages that start at a verse, such as "v1" of
// "genesis-11", their events earliest first.
func (n *Notes) EventsBeside(chapter, verse string) []Passage {
	var passages []Passage

	for _, event := range n.EventsInOrder() {
		for _, verses := range n.Events[event.Note].Verses {
			if verses.Note == chapter && verses.Verse == verse {
				passages = append(passages, Passage{event, verses})
			}
		}
	}

	return passages
}

// PeriodsBeside returns the periods whose events cover the chapter from this
// verse on, earliest first.
func (n *Notes) PeriodsBeside(chapter, verse string) []model.Link {
	var periods []model.Link

	for _, passage := range n.EventsBeside(chapter, verse) {
		period := n.Events[passage.Event.Note].TimePeriod
		if n.firstVerseOf(period.Note, chapter) == verse {
			periods = append(periods, period)
		}
	}

	return n.earliestPeriodFirst(periods)
}

// firstVerseOf returns the first verse of the chapter that an event in the
// period covers. There must be one.
func (n *Notes) firstVerseOf(period, chapter string) string {
	var verses []model.Link

	for _, event := range n.Events {
		if event.TimePeriod.Note != period {
			continue
		}

		for _, link := range event.Verses {
			if link.Note == chapter {
				verses = append(verses, link)
			}
		}
	}

	return firstVerse(verses).Verse
}
