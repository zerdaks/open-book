package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

var errNoPlace = errors.New("link to a place that is not in the file")

// TheographicPlace is one place. Its lists hold other entries' IDs.
type TheographicPlace struct {
	ID     string                 `json:"id"     yaml:"id"` // "recgQtoCtBjbsPwAw"
	Fields TheographicPlaceFields `json:"fields" yaml:"fields"`
}

type TheographicPlaceFields struct {
	DisplayTitle string   `json:"displayTitle" yaml:"display_title,omitempty"` // "Abana"
	ESVName      string   `json:"esvName"      yaml:"esv_name,omitempty"`
	KJVName      string   `json:"kjvName"      yaml:"kjv_name,omitempty"`
	Aliases      string   `json:"aliases"      yaml:"aliases,omitempty"`       // "Zion, Jebus, Salem, City of God"
	OtherNames   []string `json:"otherNames"   yaml:"other_names,omitempty"`   // places that are this one under another name
	FeatureType  string   `json:"featureType"  yaml:"feature_type,omitempty"`  // "Water"
	Latitude     string   `json:"latitude"     yaml:"latitude,omitempty"`      // "33.514135"
	Longitude    string   `json:"longitude"    yaml:"longitude,omitempty"`     // "36.294504"
	PartOf       []string `json:"partOf"       yaml:"part_of,omitempty"`       // places
	OpenBibleURI string   `json:"openBibleUri" yaml:"openbible_uri,omitempty"` // "https://www.openbible.info/geo/ancient/aea17b7"
	Verses       []string `json:"verses"       yaml:"-"`
}

// ReadTheographicPlaces reads theographic-places.json: a list of places.
func ReadTheographicPlaces(file []byte) ([]TheographicPlace, error) {
	var places []TheographicPlace
	if err := json.Unmarshal(file, &places); err != nil {
		return nil, fmt.Errorf("theographic-places.json: %w", err)
	}

	if err := theographicPlaces(places).check(); err != nil {
		return nil, fmt.Errorf("theographic-places.json: %w", err)
	}

	return places, nil
}

// theographicPlaces is every place in the file.
type theographicPlaces []TheographicPlace

// check returns the first rule that the places break.
func (p theographicPlaces) check() error {
	rules := []func() error{
		p.placeLinksAreToPlaces,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// placeLinksAreToPlaces checks that the places each one is part of, and its other names, are in the file.
func (p theographicPlaces) placeLinksAreToPlaces() error {
	ids := make(map[string]bool, len(p))
	for _, place := range p {
		ids[place.ID] = true
	}

	for _, place := range p {
		for _, id := range slices.Concat(place.Fields.PartOf, place.Fields.OtherNames) {
			if !ids[id] {
				return fmt.Errorf("%s: %w: %q", place.ID, errNoPlace, id)
			}
		}
	}

	return nil
}
