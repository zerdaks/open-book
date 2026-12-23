package mapdata

import (
	"errors"
	"fmt"
)

// Kind is what a map draws a place as, each with its Wikidata item.
type Kind string

const (
	Settlement Kind = "settlement" // Q486972
	Region     Kind = "region"     // Q82794
	Water      Kind = "water"      // Q15324
	Landform   Kind = "landform"   // Q271669
	Structure  Kind = "structure"  // Q811979
	Other      Kind = "other"      // not in Wikidata
)

// kinds has every place type in the schema.
var kinds = map[string]Kind{
	"settlement":             Settlement,
	"district in settlement": Settlement,
	"campsite":               Settlement,

	"region": Region,

	"body of water": Water,
	"river":         Water,
	"spring":        Water,
	"wadi":          Water,
	"canal":         Water,
	"pool":          Water,

	"mountain":       Landform,
	"mountain range": Landform,
	"mountain ridge": Landform,
	"mountain pass":  Landform,
	"hill":           Landform,
	"valley":         Landform,
	"island":         Landform,
	"cliff":          Landform,
	"rock":           Landform,
	"promontory":     Landform,

	"structure":     Structure,
	"gate":          Structure,
	"road":          Structure,
	"altar":         Structure,
	"hall":          Structure,
	"fortification": Structure,
	"garden":        Structure,
	"well":          Structure,
	"ford":          Structure,

	"field":        Other,
	"forest":       Other,
	"tree":         Other,
	"mine":         Other,
	"room":         Other,
	"stone heap":   Other,
	"natural area": Other,
	"people group": Other,
	"special":      Other,
}

// order picks one kind for a place with several: Ur is a region and a settlement.
var order = []Kind{Settlement, Region, Water, Landform, Structure, Other}

var errKind = errors.New("no kind for place types")

func kindOf(placeTypes []string) (Kind, error) {
	found := map[Kind]bool{}
	for _, placeType := range placeTypes {
		found[kinds[placeType]] = true
	}

	for _, kind := range order {
		if found[kind] {
			return kind, nil
		}
	}

	return "", fmt.Errorf("%w: %q", errKind, placeTypes)
}
