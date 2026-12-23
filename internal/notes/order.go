package notes

import (
	"cmp"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
)

// EventsInOrder returns every event, earliest first.
func (n *Notes) EventsInOrder() []model.Link {
	events := make([]dated, 0, len(n.Events))
	for name, event := range n.Events {
		events = append(events, dated{name, event.Year(), event.Verses})
	}

	return inOrder(events)
}

// PeriodsInOrder returns every period, earliest first.
func (n *Notes) PeriodsInOrder() []model.Link {
	periods := make([]dated, 0, len(n.Periods))
	for name, period := range n.Periods {
		periods = append(periods, dated{name, period.Year(), nil})
	}

	return inOrder(periods)
}

// dated is an event, or a period, which has no verses.
type dated struct {
	name   string
	year   model.Year
	verses []model.Link
}

// inOrder sorts by year, then first verse, then file name.
func inOrder(list []dated) []model.Link {
	slices.SortFunc(list, func(a, b dated) int {
		return cmp.Or(
			compareYears(a.year, b.year),
			compareFirstVerses(a.verses, b.verses),
			cmp.Compare(a.name, b.name),
		)
	})

	links := make([]model.Link, 0, len(list))
	for _, note := range list {
		links = append(links, model.Link{Note: note.name})
	}

	return links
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

// compareFirstVerses puts no verses last.
func compareFirstVerses(a, b []model.Link) int {
	switch {
	case len(a) == 0 && len(b) == 0:
		return 0
	case len(a) == 0:
		return 1
	case len(b) == 0:
		return -1
	default:
		return compareVerses(firstVerse(a), firstVerse(b))
	}
}
