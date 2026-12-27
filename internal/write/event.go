package write

import (
	"fmt"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func newEvents(allSources *sources.Sources, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Event, error) { //nolint:unparam // it will fail once it fills in the notes
	events := map[string]model.Event{}

	for name, event := range allDecisions.Events {
		if happensIn(allSources, event, chapter) {
			events[decisions.NewFileName(name)] = model.Event{}
		}
	}

	return events, nil
}

// happensIn returns true if Theographic gives the event a verse in the chapter. The decisions
// cannot tell, since their links are only to people, places and groups.
func happensIn(allSources *sources.Sources, event decision.Event, chapter bible.Chapter) bool {
	prefix := fmt.Sprintf("%s.%d.", chapter.Book.Code, chapter.Number) // "Gen.11."

	for _, id := range event.TheographicID {
		for _, verse := range allSources.TheographicEvents[id].Fields.Verses {
			if strings.HasPrefix(allSources.TheographicVerses[verse].Fields.OSISRef, prefix) {
				return true
			}
		}
	}

	return false
}
