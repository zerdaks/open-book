package write

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
)

func newGroups(
	document []byte,
	groupMapping map[string][]string,
	allDecisions *decisions.Decisions,
	chapter bible.Chapter,
) (map[string]model.Group, error) {
	groups := map[string]model.Group{}

	for name, group := range allDecisions.GroupsIn(chapter) {
		ids := map[string][]string{"name": {name}, "theographic_id": group.TheographicID}
		if group.TIPNRID != "" {
			ids["tipnr_id"] = []string{group.TIPNRID}
		}

		fields, err := mapFields(document, ids, groupMapping)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		// The note has only YAML names, and JSON is YAML too.
		var note model.Group
		if err := yaml.Unmarshal(fields, &note); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		groups[newFileName(name)] = note
	}

	return groups, nil
}
