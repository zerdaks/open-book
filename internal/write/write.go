// Package write makes a chapter's notes from its brief and the agent's decisions.
package write

import (
	"fmt"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/write/mappings"
)

// NewNotes returns the notes of the brief's chapter. The chapter's current note, which has its
// highlights, is empty if there is none yet.
func NewNotes(chapterBrief brief.Brief, allDecisions *decisions.Decisions, allMappings mappings.Mappings, current model.Chapter, chapter bible.Chapter) (*notes.Notes, error) {
	// Links and skips are left out, since no mapping reads them.
	inChapter := &decisions.Decisions{
		People:  allDecisions.PeopleIn(chapter),
		Places:  allDecisions.PlacesIn(chapter),
		Groups:  allDecisions.GroupsIn(chapter),
		Events:  eventsIn(chapterBrief.Theographic.Events, allDecisions, chapter),
		Periods: periodsIn(chapterBrief.Theographic.Events, allDecisions),
	}

	document, err := newDocument(chapterBrief, inChapter)
	if err != nil {
		return nil, err
	}

	var made notes.Notes

	if made.People, err = newPeople(document, allMappings.Person, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("people: %w", err)
	}

	if made.Places, err = newPlaces(document, allMappings.Place, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("places: %w", err)
	}

	if made.Groups, err = newGroups(document, allMappings.Group, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("groups: %w", err)
	}

	if made.Events, err = newEvents(document, allMappings.Event, chapterBrief.Theographic.Events, allDecisions, chapter); err != nil {
		return nil, fmt.Errorf("events: %w", err)
	}

	if made.Periods, err = newPeriods(document, allMappings.Period, chapterBrief.Theographic.Events, allDecisions); err != nil {
		return nil, fmt.Errorf("periods: %w", err)
	}

	if made.Chapters, err = newChapter(document, allMappings.Chapter, current, chapter); err != nil {
		return nil, fmt.Errorf("chapter: %w", err)
	}

	return &made, nil
}
