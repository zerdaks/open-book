package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
)

func newPeople(allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Person, error) { //nolint:unparam // it will fail once it reads the brief
	people := map[string]model.Person{}

	for name := range allDecisions.PeopleIn(chapter) {
		people[newFileName(name)] = model.Person{}
	}

	return people, nil
}
