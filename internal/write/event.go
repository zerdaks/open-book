package write

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/source"
)

func newEvents(document []byte, eventMap map[string][]string, inChapter map[string]source.TheographicEvent, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Event, error) {
	events := map[string]model.Event{}

	named, err := eventsIn(inChapter, allDecisions, chapter)
	if err != nil {
		return nil, err
	}

	for name, event := range named {
		ids := map[string][]string{"name": {name}, "theographic_id": event.TheographicID}

		fields, err := mapFields(document, ids, eventMap)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		// The note has only YAML names, and JSON is YAML too.
		var note model.Event
		if err := yaml.Unmarshal(fields, &note); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		events[decisions.NewFileName(name)] = note
	}

	return events, nil
}

// eventsIn returns the events in the chapter, by name.
func eventsIn(inChapter map[string]source.TheographicEvent, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]decision.Event, error) {
	events := map[string]decision.Event{}

	for name, event := range allDecisions.Events {
		for _, id := range event.TheographicID {
			if _, ok := inChapter[id]; ok {
				events[name] = event
			}
		}

		// An event that is not in Theographic has its own verses.
		hasVerses, err := event.HasVersesIn(chapter)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		if hasVerses {
			events[name] = event
		}
	}

	return events, nil
}
