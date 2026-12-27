package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func newPlaces(_ *sources.Sources, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Place, error) { //nolint:unparam // it will fail once it reads the sources
	places := map[string]model.Place{}

	for name := range allDecisions.PlacesIn(chapter) {
		places[decisions.NewFileName(name)] = model.Place{}
	}

	return places, nil
}
