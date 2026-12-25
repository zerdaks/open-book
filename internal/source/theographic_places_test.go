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
			Aliases:      "Barada, Amana",
			OtherNames:   []string{"rec2"},
			FeatureType:  "Water",
			Latitude:     "33.514135",
			Longitude:    "36.294504",
			PartOf:       []string{"rec3"},
			OpenBibleURI: "https://www.openbible.info/geo/ancient/aea17b7",
			Verses:       []string{"recVerse1", "recVerse2"},
		}},
		{ID: "rec2", Fields: TheographicPlaceFields{DisplayTitle: "Amana", KJVName: "Amana"}},
		{ID: "rec3"},
	}, places)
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

func TestReadTheographicPlaces_PlaceLinksAreToPlaces(t *testing.T) {
	for _, field := range []string{"partOf", "otherNames"} {
		_, err := ReadTheographicPlaces([]byte(`[{"id": "rec1", "fields": {"` + field + `": ["rec2", "rec3"]}}, {"id": "rec2"}]`))
		require.ErrorIs(t, err, errNoPlace, field)
		require.EqualError(t, err, `theographic-places.json: rec1: link to a place that is not in the file: "rec3"`, field)
	}
}
