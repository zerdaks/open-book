package source

import (
	"encoding/json"
	"fmt"
)

// TheographicGroup is one group of people. Its lists hold other entries' IDs.
type TheographicGroup struct {
	ID     string                 `json:"id"     yaml:"id"` // "rechHR2dYztVvgNWa"
	Fields TheographicGroupFields `json:"fields" yaml:"fields"`
}

type TheographicGroupFields struct {
	Name    string   `json:"groupName" yaml:"name,omitempty"`    // "Tribe of Levi"
	Members []string `json:"members"   yaml:"members,omitempty"` // people
	PartOf  []string `json:"partOf"    yaml:"part_of,omitempty"` // groups
}

// ReadTheographicGroups reads theographic-people-groups.json: a list of groups.
func ReadTheographicGroups(file []byte) ([]TheographicGroup, error) {
	var groups []TheographicGroup
	if err := json.Unmarshal(file, &groups); err != nil {
		return nil, fmt.Errorf("theographic-people-groups.json: %w", err)
	}

	return groups, nil
}
