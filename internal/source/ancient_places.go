package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var errLatLon = errors.New("not two numbers")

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
	LatLon LatLon `json:"lonlat" yaml:"lat_lon,omitempty,flow"` // nil if it has no point
}

// LatLon is a latitude and a longitude. The file has them the other way round, as text:
// "39.032778,36.864444".
type LatLon []float64

// UnmarshalJSON reads the file's text.
func (l *LatLon) UnmarshalJSON(value []byte) error {
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		return fmt.Errorf("lonlat: %w", err)
	}

	lonText, latText, _ := strings.Cut(text, ",")

	lon, err := parseDegrees(lonText)
	if err != nil {
		return fmt.Errorf("lonlat: %w: %q", err, text)
	}

	lat, err := parseDegrees(latText)
	if err != nil {
		return fmt.Errorf("lonlat: %w: %q", err, text)
	}

	*l = LatLon{lat, lon}

	return nil
}

// parseDegrees refuses "NaN" and "Inf", which ParseFloat reads.
func parseDegrees(text string) (float64, error) {
	degrees, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(degrees) || math.IsInf(degrees, 0) {
		return 0, errLatLon
	}

	return degrees, nil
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
