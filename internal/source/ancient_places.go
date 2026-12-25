package source

import (
	"encoding/json"
	"fmt"
	"strings"
)

// AncientPlace is a place the Bible names, with the sites it may have been at.
type AncientPlace struct {
	ID       string       `json:"id"`          // "a6d9af3"
	Name     string       `json:"friendly_id"` // "Haran"
	Types    []string     `json:"types"`       // "settlement"
	Verses   []PlaceVerse `json:"verses"`
	Sites    []Site       `json:"identifications"` // the highest score first
	LinkedID LinkedID     `json:"linked_data"`
}

type PlaceVerse struct {
	OSIS string `json:"osis"` // "Gen.11.31"
}

// Site is a modern place, or another ancient one, that a place may be.
type Site struct {
	ID        string     `json:"id"`      // "mc9a69d"
	Special   string     `json:"special"` // given instead of an ID, such as "not_a_place"
	Score     Score      `json:"score"`
	Locations []Location `json:"resolutions"`
}

type Score struct {
	Total int `json:"time_total"` // can be negative
}

type Location struct {
	LonLat string `json:"lonlat"` // "39.032778,36.864444", or empty if it has no point
}

// LinkedID holds a place's IDs in other sources, which the file names by code.
type LinkedID struct {
	TIPNR    TIPNRID    `json:"s3b25cf"`
	Wikidata WikidataID `json:"s7cc8b2"`
}

type TIPNRID struct {
	ID  string   `json:"id"`  // "Haran@Gen.11.31"
	IDs []string `json:"ids"` // given instead of ID when there are several
}

type WikidataID struct {
	ID       string `json:"id"`       // "Q199547"
	Modifier string `json:"modifier"` // "not" if the item is not this place, or "modern"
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
