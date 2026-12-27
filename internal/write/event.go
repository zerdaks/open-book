package write

import (
	"fmt"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/source"
)

func newEvents(inChapter map[string]source.TheographicEvent, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Event, error) {
	events := map[string]model.Event{}

	for name, event := range allDecisions.Events {
		for _, id := range event.TheographicID {
			if _, ok := inChapter[id]; ok {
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
