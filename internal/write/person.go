package write

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
)

func newPeople(
	document []byte,
	personMapping map[string][]string,
	allDecisions *decisions.Decisions,
	chapter bible.Chapter,
) (map[string]model.Person, error) {
	people := map[string]model.Person{}

	for name, person := range allDecisions.PeopleIn(chapter) {
		ids := map[string][]string{"name": {name}, "theographic_id": person.TheographicID}
		if person.TIPNRID != "" {
			ids["tipnr_id"] = []string{person.TIPNRID}
		}

		fields, err := mapFields(document, ids, personMapping)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		// The note has only YAML names, and JSON is YAML too.
		var note model.Person
		if err := yaml.Unmarshal(fields, &note); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		people[newFileName(name)] = note
	}

	return people, nil
}
