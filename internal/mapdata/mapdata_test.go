package mapdata

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestPlaces(t *testing.T) {
	border := func(verse model.Link, places ...string) model.Border {
		links := make([]model.Link, 0, len(places))
		for _, place := range places {
			links = append(links, model.Link{Note: place})
		}

		return model.Border{BorderOf: model.Link{Note: "canaan"}, Verses: []model.Link{verse}, BorderPlaces: links}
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
			"a": border(model.Link{Note: "numbers-34", Verse: "v2", Text: "Numbers 34:2"}, "gaza", "lasha", "sidon"),
			"b": border(model.Link{Note: "genesis-10", Verse: "v19", Text: "Genesis 10:19"}, "sidon", "gaza", "lasha"),
			"c": border(model.Link{Note: "joshua-1", Verse: "v4", Text: "Joshua 1:4"}, "sidon", "zedad", "gaza"),
		},
		Relations: relations.Relations{Notes: map[string]relations.Note{"canaan": {Borders: []model.Link{{Note: "b"}, {Note: "a"}, {Note: "c"}}}}},
	}

	places := Places(all)
	town := View{Zoom: placeZoom}
	assert.Equal(t, []Place{
		{
			Name: "Canaan", Coordinates: []float64{32.5, 35}, Href: "/places/canaan/", Kind: Region,
			Outlines: []Outline{
				{"Genesis 10:19", [][]float64{sidon, gaza, lasha}},
				{"Numbers 34:2", [][]float64{gaza, lasha, sidon}},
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
			VerseCount: 10,
		},
	}}

	all.Relations.Notes = map[string]relations.Note{"haran-city": {Mentions: []model.Link{
		{Note: "genesis-11", Verse: "v31"}, {Note: "genesis-11", Verse: "v32"}, {Note: "1-samuel-3", Verse: "v1"},
	}}}

	data, err := json.Marshal(Places(all))
	require.NoError(t, err)
	assert.JSONEq(t, `[
		{"name": "Haran", "coordinate_location": [36.86, 39.03], "href": "/places/haran-city/", "kind": "settlement",
			"verse_count": 10, "chapters": ["/bible/genesis/11/", "/bible/1-samuel/3/"], "view": {"zoom": 7.3}},
		{"name": "Haran", "coordinate_location": [36.86, 39.03], "href": "/places/haran/", "kind": "region", "view": {"zoom": 5}}
	]`, string(data))
}
