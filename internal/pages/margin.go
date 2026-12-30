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

	beside := all.Relations.Verses[file][verse.ID]

	for _, period := range beside.Periods {
		margin.Periods = append(margin.Periods, linkToPeriod(all, period))
	}

	for _, event := range beside.Events {
		for _, verses := range all.Events[event.Note].Verses {
			if verses.Note == file && verses.Verse == verse.ID {
				margin.Events = append(margin.Events, linkToPassage(all, event, verses))
			}
		}
	}

	for _, related := range all.Chapters[file].Text.RelatedTo(verse) {
		margin.Related = append(margin.Related, RelatedVerse{linkToVerse(all, related.Link), related.Score})
	}

	return margin
}

// linkToPassage links to the event, and names the verses if it covers several.
func linkToPassage(all *notes.Notes, event, verses model.Link) Link {
	link := linkToEvent(all, event)

	if first, last := verses.Verses(); last > first {
		link.Name += fmt.Sprintf(" (%d–%d)", first, last)
	}

	return link
}
