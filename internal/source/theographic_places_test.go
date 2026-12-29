package source

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadTheographicPlaces(t *testing.T) {
	places, err := ReadTheographicPlaces([]byte(`[
		{"id": "rec1", "createdTime": "not kept", "fields": {
			"displayTitle": "Abana", "esvName": "Abanah", "kjvName": "Abana river", "aliases": "Barada, Amana",
			"otherNames": ["rec2"], "featureType": "Water", "latitude": "33.514135", "longitude": "36.294504",
			"partOf": ["rec3"], "openBibleUri": "https://www.openbible.info/geo/ancient/aea17b7",
			"verses": ["recVerse1", "recVerse2"], "verseCount": 2}},
		{"id": "rec2", "fields": {"displayTitle": "Amana", "kjvName": "Amana"}},
		{"id": "rec3"}
	]`))
	require.NoError(t, err)

	assert.Equal(t, []TheographicPlace{
		{ID: "rec1", Fields: TheographicPlaceFields{
			DisplayTitle: "Abana",
			ESVName:      "Abanah",
			KJVName:      "Abana river",
			Aliases:      TheographicNames{"Barada", "Amana"},
			OtherNames:   []string{"rec2"},
			FeatureType:  "Water",
			Latitude:     "33.514135",
			Longitude:    "36.294504",
			PartOf:       []string{"rec3"},
			OpenBibleURI: "https://www.openbible.info/geo/ancient/aea17b7",
			Verses:       []string{"recVerse1", "recVerse2"},
			VerseCount:   2,
		}},
		{ID: "rec2", Fields: TheographicPlaceFields{DisplayTitle: "Amana", KJVName: "Amana", VerseCount: 2}},
		{ID: "rec3"},
	}, places)
}

func TestReadTheographicPlaces_VerseCount(t *testing.T) {
	places, err := ReadTheographicPlaces([]byte(`[
		{"id": "recBabel", "fields": {"verses": ["recVerse1", "recVerse2"]}},
		{"id": "recBabylon", "fields": {"otherNames": ["recBabel", "recPekod"], "verses": ["recVerse3", "recVerse4"]}},
		{"id": "recPekod", "fields": {"verses": ["recVerse4", "recVerse5"]}},
		{"id": "recUr", "fields": {"verses": ["recVerse1"]}}
	]`))
	require.NoError(t, err)

	counts := map[string]int{}
	for _, place := range places {
		counts[place.ID] = place.Fields.VerseCount
	}

	// Babylon and Pekod share recVerse4.
	assert.Equal(t, map[string]int{"recBabel": 5, "recBabylon": 5, "recPekod": 5, "recUr": 1}, counts)
}

func TestReadTheographicPlaces_Refuses(t *testing.T) {
	for name, file := range map[string]string{
		"an empty file":      "",
		"not a list":         `{"id": "rec1"}`,
		"verses, not a list": `[{"id": "rec1", "fields": {"verses": "recVerse1"}}]`,
	} {
		_, err := ReadTheographicPlaces([]byte(file))
		require.ErrorContains(t, err, "theographic-places.json", name)
	}
}
