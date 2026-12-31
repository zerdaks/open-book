// Package mapdata makes the list of places that the site's maps draw.
package mapdata

import (
	"cmp"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/pages"
)

type Place struct {
	Name        string    `json:"name"`                // "Haran", not "Haran (city)"
	Coordinates []float64 `json:"coordinate_location"` // latitude and longitude
	Href        string    `json:"href"`                // "/places/haran-city/"
	Kind        Kind      `json:"kind"`
	VerseCount  int       `json:"verse_count,omitempty"`
	Chapters    []string  `json:"chapters,omitempty"` // the chapters that mention it, such as "/bible/genesis/12/"
	Outlines    []Outline `json:"outlines,omitempty"`
	View        View      `json:"view"`
}

type Outline struct {
	Label       string      `json:"label"` // "Genesis 10:19–20"
	Coordinates [][]float64 `json:"coordinates"`
}

// View has Bounds, or Zoom if there are no outlines.
type View struct {
	Zoom   float64      `json:"zoom,omitempty"`
	Bounds [][2]float64 `json:"bounds,omitempty"` // south-west and north-east corners
}

const (
	regionZoom = 5
	placeZoom  = 7.3
)

// Places returns every place that has coordinates, by address.
func Places(all *notes.Notes) []Place {
	places := make([]Place, 0, len(all.Places)) // not nil

	for file, place := range all.Places {
		if !place.HasSite() {
			continue
		}

		kind := kindOf(place.PlaceType)
		outlines := outlinesOf(all, file)

		places = append(places, Place{
			Name:        place.Aliases.ShortName(),
			Coordinates: place.CoordinateLocation,
			Href:        "/places/" + file + "/",
			Kind:        kind,
			VerseCount:  place.VerseCount,
			Chapters:    chaptersOf(all, file),
			Outlines:    outlines,
			View:        newView(kind, outlines),
		})
	}

	slices.SortFunc(places, func(a, b Place) int { return cmp.Compare(a.Href, b.Href) })

	return places
}

func chaptersOf(all *notes.Notes, place string) []string {
	var chapters []string

	for _, link := range all.Relations.Notes[place].Mentions {
		href := pages.ChapterHref(link.Note)
		// A chapter's mentions are together.
		if len(chapters) == 0 || chapters[len(chapters)-1] != href {
			chapters = append(chapters, href)
		}
	}

	return chapters
}

// outlinesOf leaves out a border with a place that has no coordinates.
func outlinesOf(all *notes.Notes, region string) []Outline {
	var outlines []Outline

	for _, link := range all.Relations.Notes[region].Borders {
		border := all.Borders[link.Note]
		if coordinates, ok := coordinatesOf(all, border.BorderPlaces); ok {
			outlines = append(outlines, Outline{border.Reference(), coordinates})
		}
	}

	return outlines
}

func coordinatesOf(all *notes.Notes, places []model.Link) ([][]float64, bool) {
	coordinates := make([][]float64, 0, len(places))

	for _, link := range places {
		place, _ := all.Place(link)
		if !place.HasSite() {
			return nil, false
		}

		coordinates = append(coordinates, place.CoordinateLocation)
	}

	return coordinates, true
}

func newView(kind Kind, outlines []Outline) View {
	switch {
	case len(outlines) > 0:
		return View{Bounds: boundsOf(outlines)}
	case kind == Region:
		return View{Zoom: regionZoom}
	default:
		return View{Zoom: placeZoom}
	}
}

func boundsOf(outlines []Outline) [][2]float64 {
	var latitudes, longitudes []float64

	for _, outline := range outlines {
		for _, at := range outline.Coordinates {
			latitudes = append(latitudes, at[0])
			longitudes = append(longitudes, at[1])
		}
	}

	return [][2]float64{
		{slices.Min(latitudes), slices.Min(longitudes)},
		{slices.Max(latitudes), slices.Max(longitudes)},
	}
}
