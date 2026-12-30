package notes

import "github.com/zerdaks/open-book/internal/model"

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
