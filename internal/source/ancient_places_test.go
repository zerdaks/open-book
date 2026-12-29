package source

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	haran = `{"id": "a6d9af3", "friendly_id": "Haran", "types": ["settlement"], "comment": "not kept",
		"verses": [{"osis": "Gen.11.31", "readable": "Gen 11:31"}, {"osis": "Gen.12.4"}],
		"identifications": [
			{"id": "mc9a69d", "score": {"time_total": 922}, "resolutions": [{"lonlat": "39.032778,36.864444"}, {"lonlat": "39.1,36.9"}]},
			{"special": "not_a_place", "score": {"time_total": -5}, "resolutions": [{"special": "not_a_place"}]}],
		"linked_data": {"s3b25cf": {"id": "Haran@Gen.11.31"}, "s7cc8b2": {"id": "Q199547"}}}`
	adamah = `{"id": "a1", "friendly_id": "Adamah", "types": ["settlement"], "identifications": [],
		"linked_data": {"s3b25cf": {"ids": ["Adamah@Jos.19.36", "Adam@Jos.3.16"]}, "s7cc8b2": {"id": "Q2605670", "modifier": "not"}}}`
)

func TestReadAncientPlaces(t *testing.T) {
	places, err := ReadAncientPlaces([]byte(oneLine(haran) + "\n" + oneLine(adamah)))
	require.NoError(t, err)

	assert.Equal(t, []AncientPlace{
		{
			ID:     "a6d9af3",
			Name:   "Haran",
			Types:  []string{"settlement"},
			Verses: []PlaceVerse{{"Gen.11.31"}, {"Gen.12.4"}},
			Sites: []Site{
				{ID: "mc9a69d", Score: Score{922}, Locations: []Location{{LatLon{36.864444, 39.032778}}, {LatLon{36.9, 39.1}}}},
				{Special: "not_a_place", Score: Score{-5}, Locations: []Location{{}}},
			},
			LinkedID: LinkedID{TIPNR: TIPNRID{ID: "Haran@Gen.11.31"}, Wikidata: WikidataID{ID: "Q199547"}},
		},
		{
			ID:    "a1",
			Name:  "Adamah",
			Types: []string{"settlement"},
			Sites: []Site{},
			LinkedID: LinkedID{
				TIPNR:    TIPNRID{IDs: []string{"Adamah@Jos.19.36", "Adam@Jos.3.16"}},
				Wikidata: WikidataID{ID: "Q2605670", Modifier: "not"},
			},
		},
	}, places)
}

func TestReadAncientPlaces_Refuses(t *testing.T) {
	for name, line := range map[string]string{
		"a blank line":       "",
		"not JSON":           "Haran",
		"a score in words":   `{"identifications": [{"score": {"time_total": "high"}}]}`,
		"a lonlat in words":  `{"identifications": [{"resolutions": [{"lonlat": "east,north"}]}]}`,
		"an empty lonlat":    `{"identifications": [{"resolutions": [{"lonlat": ""}]}]}`,
		"one number":         `{"identifications": [{"resolutions": [{"lonlat": "39.032778"}]}]}`,
		"three numbers":      `{"identifications": [{"resolutions": [{"lonlat": "39.032778,36.864444,1"}]}]}`,
		"NaN":                `{"identifications": [{"resolutions": [{"lonlat": "NaN,36.864444"}]}]}`,
		"a lonlat, not text": `{"identifications": [{"resolutions": [{"lonlat": 39.032778}]}]}`,
	} {
		_, err := ReadAncientPlaces([]byte(oneLine(haran) + "\n" + line + "\n"))
		require.ErrorContains(t, err, "geocoding-ancient.jsonl: line 2", name)
	}
}

// oneLine puts a place on one line, as the file does.
func oneLine(place string) string {
	return strings.ReplaceAll(place, "\n", "")
}
