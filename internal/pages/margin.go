package pages

import (
	"fmt"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// Margin is what stands beside a verse.
type Margin struct {
	Periods []Link         `json:"periods,omitempty"`
	Events  []Link         `json:"events,omitempty"` // "Tower of Babel (1–9)"
	Related []RelatedVerse `json:"related,omitempty"`
}

type RelatedVerse struct {
	Link

	Score *int `json:"score,omitempty"` // nil if it has none
}

// newMargin takes the name of the chapter's file, such as "genesis-11".
func newMargin(all *notes.Notes, file string, verse model.Verse) Margin {
	var margin Margin

	for _, period := range all.PeriodsBeside(file, verse.ID) {
		margin.Periods = append(margin.Periods, linkToPeriod(all, period))
	}

	for _, passage := range all.EventsBeside(file, verse.ID) {
		margin.Events = append(margin.Events, linkToPassage(all, passage))
	}

	for _, related := range all.Chapters[file].Text.RelatedTo(verse) {
		margin.Related = append(margin.Related, RelatedVerse{linkToVerse(all, related.Link), related.Score})
	}

	return margin
}

// linkToPassage links to the event, and names the verses if it covers several.
func linkToPassage(all *notes.Notes, passage notes.Passage) Link {
	link := linkToEvent(all, passage.Event)

	if first, last := passage.Verses.Verses(); last > first {
		link.Name += fmt.Sprintf(" (%d–%d)", first, last)
	}

	return link
}
