package source

import (
	"encoding/json"
	"fmt"
)

// TheographicPlace is one place. Its lists hold other entries' IDs.
type TheographicPlace struct {
	ID     string                 `json:"id"     yaml:"id"` // "recgQtoCtBjbsPwAw"
	Fields TheographicPlaceFields `json:"fields" yaml:"fields"`
}

type TheographicPlaceFields struct {
	DisplayTitle string           `json:"displayTitle" yaml:"display_title,omitempty"` // "Abana"
	ESVName      string           `json:"esvName"      yaml:"esv_name,omitempty"`
	KJVName      string           `json:"kjvName"      yaml:"kjv_name,omitempty"`
	Aliases      TheographicNames `json:"aliases"      yaml:"aliases,omitempty"`       // "Zion", "Jebus", "Salem", "City of God"
	OtherNames   []string         `json:"otherNames"   yaml:"other_names,omitempty"`   // places that are this one under another name
	FeatureType  string           `json:"featureType"  yaml:"feature_type,omitempty"`  // "Water"
	Latitude     string           `json:"latitude"     yaml:"latitude,omitempty"`      // "33.514135"
	Longitude    string           `json:"longitude"    yaml:"longitude,omitempty"`     // "36.294504"
	PartOf       []string         `json:"partOf"       yaml:"part_of,omitempty"`       // places
	OpenBibleURI string           `json:"openBibleUri" yaml:"openbible_uri,omitempty"` // "https://www.openbible.info/geo/ancient/aea17b7"
	Verses       []string         `json:"verses"       yaml:"-"`
	VerseCount   int              `json:"-"            yaml:"verse_count,omitempty"` // worked out from Verses, and those of its other names
}

// ReadTheographicPlaces reads theographic-places.json: a list of places.
func ReadTheographicPlaces(file []byte) ([]TheographicPlace, error) {
	var places []TheographicPlace
	if err := json.Unmarshal(file, &places); err != nil {
		return nil, fmt.Errorf("theographic-places.json: %w", err)
	}

	for i, place := range places {
		places[i].Fields.VerseCount = len(place.Fields.Verses)
	}

	shareVerseCounts(places)

	return places, nil
}

// shareVerseCounts gives a place and its other names, such as Babylon and Babel, the number of
// different verses across them all.
func shareVerseCounts(places []TheographicPlace) {
	indexes := make(map[string]int, len(places))
	for i, place := range places {
		indexes[place.ID] = i
	}

	for i, place := range places {
		if len(place.Fields.OtherNames) == 0 {
			continue
		}

		same := []int{i}

		for _, id := range place.Fields.OtherNames {
			if other, ok := indexes[id]; ok {
				same = append(same, other)
			}
		}

		verses := map[string]bool{}

		for _, index := range same {
			for _, verse := range places[index].Fields.Verses {
				verses[verse] = true
			}
		}

		for _, index := range same {
			places[index].Fields.VerseCount = len(verses)
		}
	}
}
