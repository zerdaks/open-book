package write

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func newPeriods(document []byte, periodMap map[string][]string, allSources *sources.Sources, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Period, error) {
	periods := map[string]model.Period{}

	for name, period := range periodsIn(allSources, allDecisions, chapter) {
		ids := map[string][]string{"name": {name}, "theographic_id": period.TheographicID}

		fields, err := mapFields(document, ids, periodMap)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		// The note has only YAML names, and JSON is YAML too.
		var note model.Period
		if err := yaml.Unmarshal(fields, &note); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		periods[decisions.NewFileName(name)] = note
	}

	return periods, nil
}

// periodsIn returns the periods with an event in the chapter, by name.
func periodsIn(allSources *sources.Sources, allDecisions *decisions.Decisions, chapter bible.Chapter) map[string]decision.Period {
	periods := map[string]decision.Period{}
	inChapter := eventIDsIn(allSources, chapter)

	for name, period := range allDecisions.Periods {
		for _, id := range period.TheographicID {
			if inChapter[id] {
				periods[name] = period
			}
		}
	}

	return periods
}
