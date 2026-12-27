package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func newPeriods(allSources *sources.Sources, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Period, error) { //nolint:unparam // it will fail once it fills in the notes
	periods := map[string]model.Period{}
	inChapter := eventIDsIn(allSources, chapter)

	for name, period := range allDecisions.Periods {
		for _, id := range period.TheographicID {
			if inChapter[id] {
				periods[decisions.NewFileName(name)] = model.Period{}
			}
		}
	}

	return periods, nil
}

// eventIDsIn returns the IDs of the events with a verse in the chapter, such as Abraham's birth,
// and of their parents, the events they are part of, such as his lifetime.
func eventIDsIn(allSources *sources.Sources, chapter bible.Chapter) map[string]bool {
	var eventIDs []string

	for eventID := range allSources.TheographicEvents {
		if hasVerseIn(allSources, []string{eventID}, chapter) {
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
