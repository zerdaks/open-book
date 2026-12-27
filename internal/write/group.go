package write

import (
	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func newGroups(_ *sources.Sources, allDecisions *decisions.Decisions, chapter bible.Chapter) (map[string]model.Group, error) { //nolint:unparam // it will fail once it reads the sources
	var names []string // every name in the chapter's verses, such as "Ur (city)" and "Chaldeans"

	for _, verse := range allDecisions.Links[chapter.String()] {
		for _, link := range verse {
			names = append(names, link.Name)
		}
	}

	groups := map[string]model.Group{}

	for _, name := range names {
		if _, ok := allDecisions.Groups[name]; ok {
			groups[decisions.NewFileName(name)] = model.Group{}
		}
	}

	return groups, nil
}
