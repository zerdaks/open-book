package source

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	harran = `{"id": "mc9a69d", "friendly_id": "Harran", "lonlat": "39.032778,36.864444", "class": "not kept", ` +
		`"coordinates_source": {"id": "Q199547", "source_id": "s7cc8b2", "type": "wikidata"}}` + "\n"
	fromPleiades = `{"id": "m1", "friendly_id": "Ur", "lonlat": "46.1,30.9", ` +
		`"coordinates_source": {"id": "912985", "type": "pleiades"}}` + "\n"
	fromNoSource = `{"id": "m2", "friendly_id": "Babylon", "lonlat": "44.4,32.5"}` + "\n"
)

func TestReadModernPlaces(t *testing.T) {
	places, err := ReadModernPlaces([]byte(harran + fromPleiades + fromNoSource))
	require.NoError(t, err)

	assert.Equal(t, []ModernPlace{
		{
			ID: "mc9a69d", Name: "Harran", LonLat: "39.032778,36.864444",
			CoordinatesSource: CoordinatesSource{Type: "wikidata", ID: "Q199547"},
		},
		{
			ID: "m1", Name: "Ur", LonLat: "46.1,30.9",
			CoordinatesSource: CoordinatesSource{Type: "pleiades", ID: "912985"},
		},
		{ID: "m2", Name: "Babylon", LonLat: "44.4,32.5"},
	}, places)

	assert.Equal(t, "Q199547", places[0].CoordinatesSource.WikidataID())
	assert.Empty(t, places[1].CoordinatesSource.WikidataID())
	assert.Empty(t, places[2].CoordinatesSource.WikidataID())
}

func TestReadModernPlaces_Refuses(t *testing.T) {
	for name, line := range map[string]string{
		"a blank line":       "",
		"not JSON":           "Harran",
		"a name in a number": `{"friendly_id": 1}`,
	} {
		_, err := ReadModernPlaces([]byte(harran + line + "\n"))
		require.ErrorContains(t, err, "geocoding-modern.jsonl: line 2", name)
	}
}
