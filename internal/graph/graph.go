// Package graph derives what the vault's notes imply but do not store, such as
// a person's children, from the links in their properties and verses.
package graph

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/sources"
	"github.com/zerdaks/open-book/internal/vault"
)

// Graph holds the links between the vault's notes. Its methods take and return
// note names, such as "abraham", and a name may have no note yet. They list
// names by date, then by first verse, then by name, with the undated last.
type Graph struct {
	notes map[string]vault.Note
	// linkedBy holds the notes that link to a note, by property.
	linkedBy    map[link][]string
	appearances map[string][]Appearance
	// position is each note's place in the order.
	position map[string]int
	// year is the year each note is placed at, if any.
	year map[string]int
}

// link is one property's link to a note.
type link struct{ target, property string }

// Appearance is a verse that names a person, place or group.
type Appearance struct {
	// Chapter is the chapter note's name, such as "genesis-12".
	Chapter string
	Verse   vault.Verse
}

// New builds the graph of a whole vault.
func New(notes []vault.Note) (*Graph, error) {
	g := &Graph{
		notes: make(map[string]vault.Note, len(notes)), linkedBy: map[link][]string{},
		appearances: map[string][]Appearance{},
	}

	var chapters []vault.Note

	for _, n := range notes {
		g.notes[n.Name] = n

		if n.IsChapter() {
			if _, _, err := brief.ParseChapter(n.Name); err != nil {
				return nil, fmt.Errorf("%s: %w", n.Path, err)
			}

			chapters = append(chapters, n)

			continue
		}

		for _, l := range n.Links {
			if l.In == vault.InProperty {
				key := link{l.Target, l.Property}
				g.linkedBy[key] = append(g.linkedBy[key], n.Name)
			}
		}
	}

	slices.SortFunc(chapters, func(x, y vault.Note) int {
		return slices.Compare(chapterKey(x.Name), chapterKey(y.Name))
	})

	for _, c := range chapters {
		g.addAppearances(c)
	}

	g.order()

	return g, nil
}

// LinkedBy returns the notes that name this one in any of the properties, such
// as the places that are located_in it.
func (g *Graph) LinkedBy(name string, properties ...string) []string {
	var names []string
	for _, p := range properties {
		names = append(names, g.linkedBy[link{name, p}]...)
	}

	return g.sorted(names)
}

// Borders returns a region's border notes in Bible order, by the first verse
// each cites.
func (g *Graph) Borders(region string) []string {
	names := slices.Clone(g.linkedBy[link{region, "border_of"}])

	slices.SortStableFunc(names, func(x, y string) int {
		return slices.Compare(firstVerse(g.notes[x]), firstVerse(g.notes[y]))
	})

	return names
}

// Children returns a person's children.
func (g *Graph) Children(name string) []string {
	return g.LinkedBy(name, "father", "mother")
}

// Siblings returns the siblings a person's note stores and those who share a
// parent, without telling full from half.
func (g *Graph) Siblings(name string) []string {
	siblings := g.links(name, "sibling")

	for _, parent := range append(g.links(name, "father"), g.links(name, "mother")...) {
		siblings = append(siblings, g.Children(parent)...)
	}

	return g.sorted(slices.DeleteFunc(siblings, func(s string) bool { return s == name }))
}

// Members returns a group's members.
func (g *Graph) Members(name string) []string {
	return g.LinkedBy(name, "member_of")
}

// Events returns the events a person or group took part in, or that happened at
// a place.
func (g *Graph) Events(name string) []string {
	return g.LinkedBy(name, "participant", "location")
}

// Appearances returns the verses that name a note, in the Bible's order.
func (g *Graph) Appearances(name string) []Appearance {
	return g.appearances[name]
}

// Timeline returns every event, or every period, in order.
func (g *Graph) Timeline(noteType string) []string {
	var names []string

	for name, n := range g.notes {
		if n.Properties["instance_of"] == noteType {
			names = append(names, name)
		}
	}

	return g.sorted(names)
}

// Year returns the year a note is placed at in the order: its own, or that of
// the event it follows or that follows it. It is false for a note placed at no
// year, which comes last.
func (g *Graph) Year(name string) (int, bool) {
	year, ok := g.year[name]

	return year, ok
}

// addAppearances records each note a chapter's verses name, once a verse.
func (g *Graph) addAppearances(chapter vault.Note) {
	verses := make(map[int]vault.Verse, len(chapter.Verses))
	for _, v := range chapter.Verses {
		verses[v.Number] = v
	}

	for _, l := range chapter.Links {
		if l.In != vault.InVerse {
			continue
		}

		found := g.appearances[l.Target]
		if n := len(found); n > 0 && found[n-1].Chapter == chapter.Name && found[n-1].Verse.Number == l.Verse {
			continue
		}

		g.appearances[l.Target] = append(found, Appearance{Chapter: chapter.Name, Verse: verses[l.Verse]})
	}
}

// links returns the notes one property of a note links to.
func (g *Graph) links(name, property string) []string {
	var targets []string

	for _, l := range g.notes[name].Links {
		if l.In == vault.InProperty && l.Property == property {
			targets = append(targets, l.Target)
		}
	}

	return targets
}

// sorted returns the names in order, each once.
func (g *Graph) sorted(names []string) []string {
	position := func(name string) int {
		if p, ok := g.position[name]; ok {
			return p
		}

		return math.MaxInt
	}

	slices.SortFunc(names, func(x, y string) int {
		return cmp.Or(cmp.Compare(position(x), position(y)), cmp.Compare(x, y))
	})

	return slices.Compact(names)
}

// order places every note. An undated event takes the year of the one it
// follows, or else of the one that follows it, and comes after or before it.
func (g *Graph) order() {
	type item struct {
		name  string
		year  int
		verse []int
	}

	years := g.years()
	g.year = years
	items := make([]item, 0, len(g.notes))

	for name, n := range g.notes {
		i := item{name: name, year: math.MaxInt, verse: firstVerse(n)}
		if year, ok := years[name]; ok {
			i.year = year
		}

		items = append(items, i)
	}

	slices.SortFunc(items, func(x, y item) int {
		return cmp.Or(cmp.Compare(x.year, y.year), slices.Compare(x.verse, y.verse), cmp.Compare(x.name, y.name))
	})

	years = make(map[string]int, len(items))
	for _, i := range items {
		years[i.name] = i.year
	}

	g.position = make(map[string]int, len(items))
	visited := map[string]bool{}

	var place func(name string)

	place = func(name string) {
		if visited[name] {
			return
		}

		visited[name] = true

		for _, before := range g.links(name, "follows") {
			if year, ok := years[before]; ok && year == years[name] {
				place(before)
			}
		}

		g.position[name] = len(g.position)
	}

	for _, i := range items {
		place(i.name)
	}
}

// years returns the year each note is placed at: its own, or that of the
// nearest dated event before or after it.
func (g *Graph) years() map[string]int {
	years := map[string]int{}

	var dated []string

	for name, n := range g.notes {
		if year, ok := n.Year(); ok {
			years[name] = year
			dated = append(dated, name)
		}
	}

	spread := func(from []string, next func(string) []string) []string {
		slices.SortFunc(from, func(x, y string) int {
			return cmp.Or(cmp.Compare(years[x], years[y]), cmp.Compare(x, y))
		})

		for i := 0; i < len(from); i++ {
			for _, name := range next(from[i]) {
				if _, known := years[name]; !known {
					years[name] = years[from[i]]
					from = append(from, name)
				}
			}
		}

		return from
	}

	dated = spread(dated, func(name string) []string { return g.linkedBy[link{name, "follows"}] })
	spread(dated, func(name string) []string { return g.links(name, "follows") })

	return years
}

// firstVerse returns the position in the Bible of the first verse an event's
// note lists, or a position after every verse.
func firstVerse(n vault.Note) []int {
	first := []int{math.MaxInt}

	for _, l := range n.Links {
		if l.In != vault.InProperty || l.Property != "verses" {
			continue
		}

		var verse int
		if _, err := fmt.Sscanf(l.Block, "v%d", &verse); err != nil {
			continue
		}

		if key := append(chapterKey(l.Target), verse); slices.Compare(key, first) < 0 {
			first = key
		}
	}

	return first
}

// chapterKey returns a chapter's book and number, for sorting.
func chapterKey(name string) []int {
	book, chapter, err := brief.ParseChapter(name)
	if err != nil {
		return []int{math.MaxInt}
	}

	return []int{slices.Index(sources.Books, book), chapter}
}
