package pages

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/model"
)

// List is what the page that lists the people, places or groups shows.
type List struct {
	Entries []Entry `json:"entries"`
}

type Entry struct {
	Name       string   `json:"name"`
	OtherNames []string `json:"other_names,omitempty"` // the list's search finds them too
	Href       string   `json:"href"`                  // "/people/abraham/"
	Verses     int      `json:"verses,omitempty"`      // how many verses name it
}

func NewPeople(people map[string]model.Person) List {
	entries := make([]Entry, 0, len(people)) // not nil, which JSON writes as null

	for file, person := range people {
		entries = append(entries, Entry{person.Aliases.Name(), person.Aliases[1:], "/people/" + file + "/", person.VerseCount})
	}

	return newList(entries)
}

func NewPlaces(places map[string]model.Place) List {
	entries := make([]Entry, 0, len(places))

	for file, place := range places {
		entries = append(entries, Entry{place.Aliases.Name(), place.Aliases[1:], "/places/" + file + "/", place.VerseCount})
	}

	return newList(entries)
}

func NewGroups(groups map[string]model.Group) List {
	entries := make([]Entry, 0, len(groups))

	for file, group := range groups {
		entries = append(entries, Entry{group.Aliases.Name(), group.Aliases[1:], "/groups/" + file + "/", 0})
	}

	return newList(entries)
}

// newList puts the entries most named first, then by name.
func newList(entries []Entry) List {
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Or(
			cmp.Compare(b.Verses, a.Verses),
			cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
			cmp.Compare(a.Href, b.Href),
		)
	})

	return List{Entries: entries}
}
