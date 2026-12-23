package mapdata

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

func TestPlaces(t *testing.T) {
	border := func(style int, verse model.Link, places ...string) model.Border {
		links := make([]model.Link, 0, len(places))
		for _, place := range places {
			links = append(links, model.Link{Note: place})
		}

		return model.Border{BorderOf: model.Link{Note: "canaan"}, Style: style, Verses: []model.Link{verse}, BorderPlaces: links}
	}

	sidon, gaza, lasha := []float64{33.56, 35.37}, []float64{31.5, 34.46}, []float64{31.6, 35.5}
	all := &notes.Notes{
		Places: map[string]model.Place{
			"canaan": {Aliases: model.Aliases{"Canaan"}, PlaceType: []string{"region"}, CoordinateLocation: []float64{32.5, 35}},
			"sidon":  {Aliases: model.Aliases{"Sidon"}, PlaceType: []string{"settlement"}, CoordinateLocation: sidon},
			"gaza":   {Aliases: model.Aliases{"Gaza"}, PlaceType: []string{"settlement"}, CoordinateLocation: gaza},
			"lasha":  {Aliases: model.Aliases{"Lasha"}, PlaceType: []string{"tree"}, CoordinateLocation: lasha},
			"zedad":  {Aliases: model.Aliases{"Zedad"}},
		},
		Borders: map[string]model.Border{
			"a": border(1, model.Link{Note: "numbers-34", Verse: "v2", Text: "Numbers 34:2"}, "gaza", "lasha", "sidon"),
			"b": border(2, model.Link{Note: "genesis-10", Verse: "v19", Text: "Genesis 10:19"}, "sidon", "gaza", "lasha"),
			"c": border(3, model.Link{Note: "joshua-1", Verse: "v4", Text: "Joshua 1:4"}, "sidon", "zedad", "gaza"),
		},
	}

	places, err := Places(all)
	require.NoError(t, err)

	town := View{Zoom: placeZoom}
	assert.Equal(t, []Place{
		{
			Name: "Canaan", Coordinates: []float64{32.5, 35}, Href: "/places/canaan/", Kind: Region,
			Outlines: []Outline{
				{"Genesis 10:19", 2, [][]float64{sidon, gaza, lasha}},
				{"Numbers 34:2", 1, [][]float64{gaza, lasha, sidon}},
			},
			View: View{Bounds: [][2]float64{{31.5, 34.46}, {33.56, 35.5}}},
		},
		{Name: "Gaza", Coordinates: gaza, Href: "/places/gaza/", Kind: Settlement, View: town},
		{Name: "Lasha", Coordinates: lasha, Href: "/places/lasha/", Kind: Other, View: town},
		{Name: "Sidon", Coordinates: sidon, Href: "/places/sidon/", Kind: Settlement, View: town},
	}, places, "without zedad, and the border through it")
}

func TestPlaces_JSON(t *testing.T) {
	at := []float64{36.86, 39.03}
	all := &notes.Notes{Places: map[string]model.Place{
		"haran": {Aliases: model.Aliases{"Haran"}, PlaceType: []string{"region"}, CoordinateLocation: at},
		"haran-city": {
			Aliases: model.Aliases{"Haran (city)"}, PlaceType: []string{"settlement"}, CoordinateLocation: at,
			Certainty: "probable", VerseCount: 10,
		},
	}}

	places, err := Places(all)
	require.NoError(t, err)

	data, err := json.Marshal(places)
	require.NoError(t, err)
	assert.JSONEq(t, `[
		{"name": "Haran", "coordinate_location": [36.86, 39.03], "href": "/places/haran-city/", "kind": "settlement",
			"certainty": "probable", "verse_count": 10, "view": {"zoom": 7.3}},
		{"name": "Haran", "coordinate_location": [36.86, 39.03], "href": "/places/haran/", "kind": "region", "view": {"zoom": 5}}
	]`, string(data))
}

func TestPlaces_NoKind(t *testing.T) {
	for _, types := range [][]string{nil, {"castle"}} {
		_, err := Places(&notes.Notes{Places: map[string]model.Place{"ur": {PlaceType: types, CoordinateLocation: []float64{30.96, 46.1}}}})
		require.ErrorIs(t, err, errKind)
	}
}
