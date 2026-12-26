package source

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ModernPlace is a place known today, which can be the site of an ancient one.
type ModernPlace struct {
	ID                string            `json:"id"                 yaml:"id"`               // "mc9a69d", as in Site
	Name              string            `json:"friendly_id"        yaml:"name,omitempty"`   // "Harran"
	LonLat            string            `json:"lonlat"             yaml:"lonlat,omitempty"` // "39.032778,36.864444"
	CoordinatesSource CoordinatesSource `json:"coordinates_source" yaml:"coordinates_source,omitempty"`
}

type CoordinatesSource struct {
	Type string `json:"type" yaml:"type,omitempty"` // "wikidata"
	ID   string `json:"id"   yaml:"id,omitempty"`   // "Q199547", or another source's own ID
}

// WikidataID returns the coordinates' Wikidata item, or "" if they have none.
func (c CoordinatesSource) WikidataID() string {
	if c.Type != "wikidata" {
		return ""
	}

	return c.ID
}

// ReadModernPlaces reads geocoding-modern.jsonl: one place per line.
func ReadModernPlaces(file []byte) ([]ModernPlace, error) {
	var places []ModernPlace

	for line := range strings.Lines(string(file)) {
		var place ModernPlace
		if err := json.Unmarshal([]byte(line), &place); err != nil {
			return nil, fmt.Errorf("geocoding-modern.jsonl: line %d: %w", len(places)+1, err)
		}

		places = append(places, place)
	}

	return places, nil
}
