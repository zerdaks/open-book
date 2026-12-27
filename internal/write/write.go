// Package write makes a chapter's notes from the sources and the agent's decisions.
package write

import (
	"fmt"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/sources"
)

// NewNotes returns the chapter's notes. The sources and the decisions must have passed
// Check. The chapter's current note, which has its highlights, is empty if there is none yet.
func NewNotes(all *sources.Sources, allDecisions *decisions.Decisions, current model.Chapter, chapter bible.Chapter) (*notes.Notes, error) {
	var (
		made notes.Notes
		err  error
	)

	if made.People, err = newPeople(all, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("people: %w", err)
	}

	if made.Places, err = newPlaces(all, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("places: %w", err)
	}

	if made.Groups, err = newGroups(all, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("groups: %w", err)
	}

	if made.Events, err = newEvents(all, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("events: %w", err)
	}

	if made.Periods, err = newPeriods(all, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("periods: %w", err)
	}

	if made.Chapters, err = newChapter(all, allDecisions, current, chapter); err != nil {
		return nil, fmt.Errorf("chapter: %w", err)
	}

	return &made, nil
}
