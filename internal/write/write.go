// Package write makes a chapter's notes from the sources and the agent's decisions.
package write

import (
	"fmt"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/sources"
)

// NewNotes returns the chapter's notes. The sources and the decisions must have passed
// Check. The chapter's current note, which has its highlights, is empty if there is none yet.
func NewNotes(allSources *sources.Sources, allDecisions *decisions.Decisions, maps Maps, current model.Chapter, chapter bible.Chapter) (*notes.Notes, error) {
	if err := check(allSources, allDecisions); err != nil {
		return nil, err
	}

	chapterBrief := brief.New(allSources, chapter)

	document, err := newDocument(chapterBrief, allDecisions)
	if err != nil {
		return nil, err
	}

	var made notes.Notes

	if made.People, err = newPeople(allSources, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("people: %w", err)
	}

	if made.Places, err = newPlaces(allSources, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("places: %w", err)
	}

	if made.Groups, err = newGroups(document, maps.Group, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("groups: %w", err)
	}

	if made.Events, err = newEvents(document, maps.Event, chapterBrief.Theographic.Events, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("events: %w", err)
	}

	if made.Periods, err = newPeriods(document, maps.Period, chapterBrief.Theographic.Events, allDecisions); err != nil {
		return nil, fmt.Errorf("periods: %w", err)
	}

	if made.Chapters, err = newChapter(allSources, allDecisions, current, chapter); err != nil {
		return nil, fmt.Errorf("chapter: %w", err)
	}

	return &made, nil
}
