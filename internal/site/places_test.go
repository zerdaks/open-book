package site

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/vault"
)

// the list holds each place with coordinates, sorted by its page's address,
// with a short name, its kind, certainty and verse count, and a region's
// outlines; a place without coordinates is left out.
func TestPlaces(t *testing.T) {
	notes := []vault.Note{
		note(t, "places/haran-city.md", "---\naliases:\n  - Haran (city)\nplace_type:\n  - settlement\n"+
			"coordinate_location: [36.86, 39.03]\ncertainty: probable\nverse_count: 10\n---\n"),
		borderPlace(t, "canaan", "[32.5, 35]"),
		borderPlace(t, "sidon", "[33.56, 35.37]"),
		borderPlace(t, "gaza", "[31.5, 34.46]"),
		borderPlace(t, "lasha", "[31.6, 35.5]"),
		borderPlace(t, "zedad", ""),
		note(t, "bible/genesis/genesis-10.md", "---\naliases:\n  - Genesis 10\n---\n19 Canaan. ^v19\n"),
		borderNote(t, "canaan-genesis-10-19", "genesis-10", 19, 1, "sidon", "gaza", "lasha"),
	}

	places, err := Places(notes)
	require.NoError(t, err)

	hrefs := make([]string, 0, len(places))
	for _, p := range places {
		hrefs = append(hrefs, p.Href)
	}

	assert.Equal(t, []string{"/places/canaan/", "/places/gaza/", "/places/haran-city/", "/places/lasha/", "/places/sidon/"}, hrefs)
	assert.Equal(t, Place{
		Name: "Haran", Coordinates: []any{36.86, 39.03}, Href: "/places/haran-city/",
		Kind: "settlement", Certainty: "probable", VerseCount: 10, View: view{Zoom: placeZoom},
	}, places[2])
	assert.Equal(t, []outline{{
		Label: "Genesis 10:19", Style: 1,
		Coordinates: [][]any{{33.56, 35.37}, {31.5, 34.46}, {31.6, 35.5}},
	}}, places[0].Outlines)
	assert.Empty(t, places[1].Outlines)
}

// a region with outlines opens fitted to all of them, one without at a wide
// zoom, and any other place close.
func TestPlaceView(t *testing.T) {
	outlines := []outline{
		{Coordinates: [][]any{{33.56, 35.37}, {31.5, 34.46}}},
		{Coordinates: [][]any{{31.6, 36}, {32, 35}}},
	}

	assert.Equal(t, view{Bounds: [][2]float64{{31.5, 34.46}, {33.56, 36}}}, placeView("region", outlines))
	assert.Equal(t, view{Zoom: regionZoom}, placeView("region", nil))
	assert.Equal(t, view{Zoom: placeZoom}, placeView("settlement", nil))
	assert.Equal(t, view{Zoom: placeZoom}, placeView("water", nil))
}

// a title without a qualifier keeps its name whole.
func TestShortName(t *testing.T) {
	assert.Equal(t, "Haran", shortName("Haran (city)"))
	assert.Equal(t, "Canaan", shortName("Canaan"))
}
