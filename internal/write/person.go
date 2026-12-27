package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func newPeople(_ *sources.Sources, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Person, error) { //nolint:unparam // it will fail once it reads the sources
	people := map[string]model.Person{}

	for name := range allDecisions.PeopleIn(chapter) {
		people[decisions.NewFileName(name)] = model.Person{}
	}

	return people, nil
}
