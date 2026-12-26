package source

import (
	"encoding/json"
	"fmt"
	"strings"
)

// AncientPlace is a place the Bible names, with the sites it may have been at.
type AncientPlace struct {
	ID       string       `json:"id"              yaml:"id"`              // "a6d9af3"
	Name     string       `json:"friendly_id"     yaml:"name,omitempty"`  // "Haran"
	Types    []string     `json:"types"           yaml:"types,omitempty"` // "settlement"
	Verses   []PlaceVerse `json:"verses"          yaml:"-"`
	Sites    []Site       `json:"identifications" yaml:"sites,omitempty"` // the highest score first
	LinkedID LinkedID     `json:"linked_data"     yaml:"linked_id,omitempty"`
}

type PlaceVerse struct {
	OSIS string `json:"osis"` // "Gen.11.31"
}

// Site is a modern place, or another ancient one, that a place may be.
type Site struct {
	ID        string     `json:"id"          yaml:"id,omitempty"`      // "mc9a69d"
	Special   string     `json:"special"     yaml:"special,omitempty"` // given instead of an ID, such as "not_a_place"
	Score     Score      `json:"score"       yaml:"score"`
	Locations []Location `json:"resolutions" yaml:"locations,omitempty"`
}

type Score struct {
	Total int `json:"time_total" yaml:"total"` // can be negative
}

type Location struct {
	LonLat string `json:"lonlat" yaml:"lonlat,omitempty"` // "39.032778,36.864444", or empty if it has no point
}

// LinkedID holds a place's IDs in other sources, which the file names by code.
type LinkedID struct {
	TIPNR    TIPNRID    `json:"s3b25cf" yaml:"tipnr,omitempty"`
	Wikidata WikidataID `json:"s7cc8b2" yaml:"wikidata,omitempty"`
}

type TIPNRID struct {
	ID  string   `json:"id"  yaml:"id,omitempty"`  // "Haran@Gen.11.31"
	IDs []string `json:"ids" yaml:"ids,omitempty"` // given instead of ID when there are several
}

type WikidataID struct {
	ID       string `json:"id"       yaml:"id,omitempty"`       // "Q199547"
	Modifier string `json:"modifier" yaml:"modifier,omitempty"` // "not" if the item is not this place, or "modern"
}

// ReadAncientPlaces reads geocoding-ancient.jsonl: one place per line.
func ReadAncientPlaces(file []byte) ([]AncientPlace, error) {
	var places []AncientPlace

	for line := range strings.Lines(string(file)) {
		var place AncientPlace
		if err := json.Unmarshal([]byte(line), &place); err != nil {
			return nil, fmt.Errorf("geocoding-ancient.jsonl: line %d: %w", len(places)+1, err)
		}

		places = append(places, place)
	}

	return places, nil
}
