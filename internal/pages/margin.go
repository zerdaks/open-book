package pages

import (
	"fmt"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// Margin is what stands beside a verse.
type Margin struct {
	Periods []Link         `json:"periods,omitempty"`
	Events  []Link         `json:"events,omitempty"` // "Tower of Babel (1–9)"
	Claims  []Link         `json:"claims,omitempty"`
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
				margin.Events = append(margin.Events, linkToPassage(linkToEvent(all, event), verses))
			}
		}
	}

	for _, claim := range beside.Claims {
		note := all.Claims[claim.Note]
		for _, verses := range slices.Concat(note.CitesWork, note.MainSubject) {
			if verses.Note == file && verses.Verse == verse.ID {
				margin.Claims = append(margin.Claims, linkToPassage(linkToClaim(all, claim), verses))
			}
		}
	}

	for _, related := range all.Chapters[file].Text.RelatedTo(verse) {
		margin.Related = append(margin.Related, RelatedVerse{linkToVerse(all, related.Link), related.Score})
	}

	return margin
}

// linkToPassage adds the verses to the link's name if there are several.
func linkToPassage(link Link, verses model.Link) Link {
	if first, last := verses.Verses(); last > first {
		link.Name += fmt.Sprintf(" (%d–%d)", first, last)
	}

	return link
}
