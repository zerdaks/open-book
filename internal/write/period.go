package write

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/source"
)

func newPeriods(
	document []byte,
	periodMapping map[string][]string,
	inChapter map[string]source.TheographicEvent,
	allDecisions *decisions.Decisions,
) (map[string]model.Period, error) {
	periods := map[string]model.Period{}

	for name, period := range periodsIn(inChapter, allDecisions) {
		ids := map[string][]string{"name": {name}, "theographic_id": period.TheographicID}

		fields, err := mapFields(document, ids, periodMapping)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		// The note has only YAML names, and JSON is YAML too.
		var note model.Period
		if err := yaml.Unmarshal(fields, &note); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		periods[newFileName(name)] = note
	}

	return periods, nil
}

// periodsIn returns the periods with an event in the chapter, by name.
func periodsIn(
	inChapter map[string]source.TheographicEvent,
	allDecisions *decisions.Decisions,
) map[string]decision.Period {
	periods := map[string]decision.Period{}

	for name, period := range allDecisions.Periods {
		for _, id := range period.TheographicID {
			if _, ok := inChapter[id]; ok {
				periods[name] = period
			}
		}
	}

	return periods
}
