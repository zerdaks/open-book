package write

import (
	"regexp"
	"strings"

	"github.com/tidwall/gjson"
)

// placeholder finds "{tipnr_id}" in "brief.tipnr.{tipnr_id}.fathers.#.id".
var placeholder = regexp.MustCompile(`\{[a-z_]+\}`)

// mapFields returns each field's values in a JSON document. The IDs are by name, such as
// "tipnr_id", and the fields give the GJSON paths to their values. A field with no values
// is left out.
func mapFields(document []byte, ids, fields map[string][]string) map[string][]string {
	mapped := map[string][]string{}

	for field, paths := range fields {
		if values := findValues(document, ids, paths); len(values) > 0 {
			mapped[field] = values
		}
	}

	return mapped
}

// findValues returns the values at the paths, in order and without repeats.
func findValues(document []byte, ids map[string][]string, paths []string) []string {
	var values []string

	seen := map[string]bool{}

	for _, path := range paths {
		for _, filled := range fillIDs(path, ids) {
			for _, result := range gjson.GetBytes(document, filled).Array() {
				value := result.String()
				if !seen[value] {
					seen[value] = true
					values = append(values, value)
				}
			}
		}
	}

	return values
}

// fillIDs returns the path once for each ID, or no path if there are none.
func fillIDs(path string, ids map[string][]string) []string {
	name := placeholder.FindString(path)
	if name == "" {
		return []string{path}
	}

	var paths []string

	for _, id := range ids[strings.Trim(name, "{}")] {
		// An ID's own dots would split the path.
		filled := strings.ReplaceAll(path, name, gjson.Escape(id))
		paths = append(paths, fillIDs(filled, ids)...) // the path can have another ID
	}

	return paths
}
