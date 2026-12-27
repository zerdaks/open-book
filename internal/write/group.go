package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func newGroups(_ *sources.Sources, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Group, error) { //nolint:unparam // it will fail once it reads the sources
	groups := map[string]model.Group{}

	for name := range allDecisions.GroupsIn(chapter) {
		groups[decisions.NewFileName(name)] = model.Group{}
	}

	return groups, nil
}
