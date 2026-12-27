package write

import (
	"fmt"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func newEvents(allSources *sources.Sources, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Event, error) { //nolint:unparam // it will fail once it fills in the notes
	events := map[string]model.Event{}

	for name, event := range allDecisions.Events {
		if hasVerseIn(allSources, event.TheographicID, chapter) {
			events[decisions.NewFileName(name)] = model.Event{}
		}
	}

	return events, nil
}

// hasVerseIn returns true if one of the events has a verse in the chapter.
func hasVerseIn(allSources *sources.Sources, eventIDs []string, chapter bible.Chapter) bool {
	prefix := fmt.Sprintf("%s.%d.", chapter.Book.Code, chapter.Number) // "Gen.11."

	for _, id := range eventIDs {
		for _, verse := range allSources.TheographicEvents[id].Fields.Verses {
			if strings.HasPrefix(allSources.TheographicVerses[verse].Fields.OSISRef, prefix) {
				return true
			}
		}
	}

	return false
}
