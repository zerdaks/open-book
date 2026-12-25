package source

import (
	"encoding/json"
	"fmt"
)

// TheographicPlace is one place in Theographic. The lists hold the IDs of its
// other entries, such as "recgQtoCtBjbsPwAw".
type TheographicPlace struct {
	ID     string                 `json:"id"` // "recgQtoCtBjbsPwAw"
	Fields TheographicPlaceFields `json:"fields"`
}

type TheographicPlaceFields struct {
	DisplayTitle string   `json:"displayTitle"` // "Abana"
	ESVName      string   `json:"esvName"`
	KJVName      string   `json:"kjvName"`
	Aliases      string   `json:"aliases"`      // "Zion, Jebus, Salem, City of God"
	OtherNames   []string `json:"otherNames"`   // places that are this one under another name
	FeatureType  string   `json:"featureType"`  // "Water"
	Latitude     string   `json:"latitude"`     // "33.514135"
	Longitude    string   `json:"longitude"`    // "36.294504"
	PartOf       []string `json:"partOf"`       // places
	OpenBibleURI string   `json:"openBibleUri"` // "https://www.openbible.info/geo/ancient/aea17b7"
	Verses       []string `json:"verses"`
}

// ReadTheographicPlaces reads theographic-places.json: a list of places.
func ReadTheographicPlaces(file []byte) ([]TheographicPlace, error) {
	var places []TheographicPlace
	if err := json.Unmarshal(file, &places); err != nil {
		return nil, fmt.Errorf("theographic-places.json: %w", err)
	}

	return places, nil
}
