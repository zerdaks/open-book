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
	Coordinates []any `json:"coordinates"`
	// Href is the address of its page, by which its own map finds it.
	Href string `json:"href"`
	// Kind is what the map draws it as: one of kinds.yaml's kinds, or "other".
	Kind string `json:"kind"`
	// Certainty is how sure OpenBible.info is of its location, if not known.
	Certainty string `json:"certainty,omitempty"`
	// VerseCount is how many verses name it, which ranks its name among others.
	VerseCount int `json:"verseCount,omitempty"`
	// Outlines holds a region's borders as the text describes them.
	Outlines []outline `json:"outlines,omitempty"`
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
