package write

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
)

func newPlaces(
	document []byte,
	placeMapping map[string][]string,
	allDecisions *decisions.Decisions,
	chapter bible.Chapter,
) (map[string]model.Place, error) {
	places := map[string]model.Place{}

	for name, place := range allDecisions.PlacesIn(chapter) {
		ids := map[string][]string{"name": {name}, "theographic_id": place.TheographicID}
		if place.TIPNRID != "" {
			ids["tipnr_id"] = []string{place.TIPNRID}
		}

		if place.OpenBible != "" {
			ids["openbible"] = []string{place.OpenBible}
		}

		if place.Site != "" {
			ids["site"] = []string{place.Site}
		}

		fields, err := mapFields(document, ids, placeMapping)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		// The note has only YAML names, and JSON is YAML too.
		var note model.Place
		if err := yaml.Unmarshal(fields, &note); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		places[newFileName(name)] = note
	}

	return places, nil
}
