package legacywrite

import (
	"fmt"
	"slices"
	"strings"
)

// blankable lists the facts each type of note can hold. point_in_time stands
// for any date, start_time and end_time included.
var blankable = []struct {
	kind       noteType
	properties []string
}{
	{person, []string{
		"father", "mother", "spouse", "sibling", "date_of_birth", "date_of_death", "place_of_birth", "place_of_death",
		"member_of",
	}},
	{place, []string{"located_in", "coordinate_location"}},
	{group, []string{"part_of"}},
	{event, []string{"part_of", "participant", "location", "time_period", "follows", "verses", "point_in_time"}},
	{period, []string{"participant", "follows", "point_in_time"}},
}

// written is one entity's note and its properties' names.
type written struct {
	entity     *entity
	properties []string
}

// blanks lists the facts the notes lack, such as "people: father: Shelah".
func blanks(notes []written) []string {
	var lines []string

	for _, row := range blankable {
		for _, property := range row.properties {
			var without []string

			total := 0

			for _, n := range notes {
				if n.entity.kind != row.kind {
					continue
				}

				total++

				if !slices.Contains(n.properties, property) &&
					(property != "point_in_time" || !slices.Contains(n.properties, "start_time")) {
					without = append(without, n.entity.name)
				}
			}

			names := strings.Join(without, ", ")
			if total > 1 && len(without) == total {
				names = fmt.Sprintf("all %d", total)
			}

			if len(without) > 0 {
				lines = append(lines, fmt.Sprintf("%s: %s: %s", folders[row.kind], property, names))
			}
		}
	}

	return lines
}
