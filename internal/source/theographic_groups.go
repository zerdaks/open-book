package source

import (
	"encoding/json"
	"errors"
	"fmt"
)

var errNoGroup = errors.New("link to a group that is not in the file")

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

	if err := theographicGroups(groups).check(); err != nil {
		return nil, fmt.Errorf("theographic-people-groups.json: %w", err)
	}

	return groups, nil
}

// theographicGroups is every group in the file.
type theographicGroups []TheographicGroup

// check returns the first rule that the groups break.
func (g theographicGroups) check() error {
	rules := []func() error{
		g.groupLinksAreToGroups,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// groupLinksAreToGroups checks that the groups each one is part of are in the file.
func (g theographicGroups) groupLinksAreToGroups() error {
	ids := make(map[string]bool, len(g))
	for _, group := range g {
		ids[group.ID] = true
	}

	for _, group := range g {
		for _, id := range group.Fields.PartOf {
			if !ids[id] {
				return fmt.Errorf("%s: %w: %q", group.ID, errNoGroup, id)
			}
		}
	}

	return nil
}
