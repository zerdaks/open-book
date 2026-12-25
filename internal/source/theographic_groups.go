package source

import (
	"encoding/json"
	"fmt"
)

// TheographicGroup is one group of people in Theographic. The lists hold the IDs
// of its other entries, such as "reccdFYIq50NyxNej".
type TheographicGroup struct {
	ID     string                 `json:"id"` // "rechHR2dYztVvgNWa"
	Fields TheographicGroupFields `json:"fields"`
}

type TheographicGroupFields struct {
	Name    string   `json:"groupName"` // "Tribe of Levi"
	Members []string `json:"members"`   // people
	PartOf  []string `json:"partOf"`    // groups
}

// ReadTheographicGroups reads theographic-people-groups.json: a list of groups.
func ReadTheographicGroups(file []byte) ([]TheographicGroup, error) {
	var groups []TheographicGroup
	if err := json.Unmarshal(file, &groups); err != nil {
		return nil, fmt.Errorf("theographic-people-groups.json: %w", err)
	}

	return groups, nil
}
