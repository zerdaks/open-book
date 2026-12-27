package write

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/tidwall/gjson"
)

// placeholder finds "{tipnr_id}" in "brief.tipnr.{tipnr_id}.fathers.#.id".
var placeholder = regexp.MustCompile(`\{[a-z_]+\}`)

// mapFields returns, as JSON, what each field's GJSON paths find in the document. The IDs are
// by name, such as "tipnr_id".
func mapFields(document []byte, ids, fields map[string][]string) ([]byte, error) {
	mapped := map[string]json.RawMessage{}

	for field, paths := range fields {
		if value := findValue(document, ids, paths); value != nil {
			mapped[field] = value
		}
	}

	data, err := json.Marshal(mapped)
	if err != nil {
		return nil, fmt.Errorf("fields: %w", err)
	}

	return data, nil
}

// findValue returns one value as it is, and a list or different values as a list.
func findValue(document []byte, ids map[string][]string, paths []string) json.RawMessage {
	var values []string

	seen := map[string]bool{}
	isList := false

	for _, path := range paths {
		for _, filled := range fillIDs(path, ids) {
			result := gjson.GetBytes(document, filled)
			isList = isList || result.IsArray()

			for _, value := range result.Array() {
				if !seen[value.Raw] {
					seen[value.Raw] = true
					values = append(values, value.Raw)
				}
			}
		}
	}

	if len(values) == 0 {
		return nil
	}

	if isList || len(values) > 1 {
		return json.RawMessage("[" + strings.Join(values, ",") + "]")
	}

	return json.RawMessage(values[0])
}

// fillIDs returns the path once for each ID.
func fillIDs(path string, ids map[string][]string) []string {
	name := placeholder.FindString(path)
	if name == "" {
		return []string{path}
	}

	var paths []string

	for _, id := range ids[strings.Trim(name, "{}")] {
		// In quotes, as in =="{name}", an ID is JSON text.
		filled := strings.ReplaceAll(path, `"`+name+`"`, string(gjson.AppendJSONString(nil, id)))
		// Elsewhere, its own dots would split the path.
		filled = strings.ReplaceAll(filled, name, gjson.Escape(id))
		paths = append(paths, fillIDs(filled, ids)...) // the path can have another ID
	}

	return paths
}
