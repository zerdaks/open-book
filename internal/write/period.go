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
