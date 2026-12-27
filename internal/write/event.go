package write

import (
	"fmt"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func newEvents(allSources *sources.Sources, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Event, error) {
	events := map[string]model.Event{}
	inChapter := eventIDsIn(allSources, chapter)

	for name, event := range allDecisions.Events {
		for _, id := range event.TheographicID {
			if inChapter[id] {
				events[decisions.NewFileName(name)] = model.Event{}
			}
		}

		// An event that is not in Theographic has its own verses.
		hasVerses, err := event.HasVersesIn(chapter)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		if hasVerses {
			events[decisions.NewFileName(name)] = model.Event{}
		}
	}

	return events, nil
}

// eventIDsIn returns the IDs of the events with a verse in the chapter, such as Abraham's birth,
// and of their parents, the events they are part of, such as his lifetime.
func eventIDsIn(allSources *sources.Sources, chapter bible.Chapter) map[string]bool {
	var eventIDs []string

	for eventID := range allSources.TheographicEvents {
		if hasVerseIn(allSources, eventID, chapter) {
			eventIDs = append(eventIDs, eventID)
		}
	}

	inChapter := map[string]bool{}

	// Add the events, then their parents, then their parents' parents, until there are none.
	for len(eventIDs) > 0 {
		var parentIDs []string

		for _, eventID := range eventIDs {
			if !inChapter[eventID] {
				inChapter[eventID] = true
				parentIDs = append(parentIDs, allSources.TheographicEvents[eventID].Fields.PartOf...)
			}
		}

		eventIDs = parentIDs
	}

	return inChapter
}

func hasVerseIn(allSources *sources.Sources, eventID string, chapter bible.Chapter) bool {
	prefix := fmt.Sprintf("%s.%d.", chapter.Book.Code, chapter.Number) // "Gen.11."

	for _, verse := range allSources.TheographicEvents[eventID].Fields.Verses {
		if strings.HasPrefix(allSources.TheographicVerses[verse].Fields.OSISRef, prefix) {
			return true
		}
	}

	return false
}
