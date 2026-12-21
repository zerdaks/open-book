package site

import (
	"sort"
	"strings"

	"github.com/zerdaks/open-book/internal/vault"
)

// Place is one place on the maps, holding everything any map needs of it.
// The site serves the list of them as places.json.
type Place struct {
	// Name is the place's title without what tells two names apart: "Haran",
	// not "Haran (city)".
	Name string `json:"name"`
	// Coordinates holds its latitude and longitude.
	Coordinates []any `json:"coordinate_location"`
	// Href is the address of its page, by which its own map finds it.
	Href string `json:"href"`
	// Kind is what the map draws it as: one of kinds.yaml's kinds, or "other".
	Kind string `json:"kind"`
	// Certainty is how sure the decisions are of the place's identification, if
	// not certain: its certainty property.
	Certainty string `json:"certainty,omitempty"`
	// VerseCount is how many verses name it, which ranks its name among others.
	VerseCount int `json:"verse_count,omitempty"`
	// Outlines holds a region's borders as the text describes them.
	Outlines []outline `json:"outlines,omitempty"`
	// View is how its own map opens.
	View view `json:"view"`
}

// view is how a place's map opens, centred on it: fitted to Bounds when it has
// them, else at Zoom.
type view struct {
	Zoom float64 `json:"zoom,omitempty"`
	// Bounds holds the south-west and north-east corners, each a latitude and
	// longitude, of all a region's outlines.
	Bounds [][2]float64 `json:"bounds,omitempty"`
}

// The zoom a place's map opens at: close for a place a point can mark, wide for
// a region with no outline to fit.
const (
	placeZoom  = 7.3
	regionZoom = 5
)

// placeView returns how the map of a place of this kind, with these outlines,
// opens.
func placeView(kind string, outlines []outline) view {
	if bounds := outlineBounds(outlines); bounds != nil {
		return view{Bounds: bounds}
	}

	if kind == "region" {
		return view{Zoom: regionZoom}
	}

	return view{Zoom: placeZoom}
}

// outlineBounds returns the south-west and north-east corners that hold every
// outline, or nothing if there are none.
func outlineBounds(outlines []outline) [][2]float64 {
	var bounds [][2]float64

	for _, o := range outlines {
		for _, at := range o.Coordinates {
			latitude, longitude, ok := latLong(at)
			if !ok {
				continue
			}

			if bounds == nil {
				bounds = [][2]float64{{latitude, longitude}, {latitude, longitude}}

				continue
			}

			bounds[0] = [2]float64{min(bounds[0][0], latitude), min(bounds[0][1], longitude)}
			bounds[1] = [2]float64{max(bounds[1][0], latitude), max(bounds[1][1], longitude)}
		}
	}

	return bounds
}

// latLong reads a latitude and longitude, each a whole or decimal number.
func latLong(at []any) (float64, float64, bool) {
	if len(at) != 2 {
		return 0, 0, false
	}

	latitude, ok := number(at[0])
	longitude, ok2 := number(at[1])

	return latitude, longitude, ok && ok2
}

// number reads a whole or decimal number, as YAML gives either.
func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	default:
		return 0, false
	}
}

// Places returns every place with coordinates, by the address of its page.
func Places(notes []vault.Note) ([]Place, error) {
	s, err := newSite(notes)
	if err != nil {
		return nil, err
	}

	var places []Place

	for _, n := range notes {
		at, ok := coordinates(n)
		if !ok || !strings.HasPrefix(n.Path, "places/") {
			continue
		}

		p := Place{
			Name:        shortName(title(n)),
			Coordinates: at,
			Href:        address(n),
			Kind:        kindOf(s.kinds, texts(n, "place_type")),
			Outlines:    s.outlines(n),
		}
		p.Certainty, _ = n.Properties["certainty"].(string)
		p.VerseCount, _ = n.Properties["verse_count"].(int)
		p.View = placeView(p.Kind, p.Outlines)

		places = append(places, p)
	}

	sort.Slice(places, func(i, j int) bool { return places[i].Href < places[j].Href })

	return places, nil
}

// shortName drops what tells two names apart, as in "Haran (city)", which a
// map has no need of.
func shortName(title string) string {
	if i := strings.Index(title, " ("); i > 0 && strings.HasSuffix(title, ")") {
		return title[:i]
	}

	return title
}
