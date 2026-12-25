package source

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ModernPlace is a place known today, which can be the site of an ancient one.
type ModernPlace struct {
	ID                string            `json:"id"`          // "mc9a69d", as in Site
	Name              string            `json:"friendly_id"` // "Harran"
	LonLat            string            `json:"lonlat"`      // "39.032778,36.864444"
	CoordinatesSource CoordinatesSource `json:"coordinates_source"`
}

type CoordinatesSource struct {
	Type string `json:"type"` // "wikidata"
	ID   string `json:"id"`   // "Q199547", or another source's own ID
}

// WikidataID returns the Wikidata item the coordinates come from, or "" if they
// come from another source.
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
