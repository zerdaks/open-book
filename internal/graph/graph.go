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
	// undated holds the notes without a year that follow no note.
	undated map[string]bool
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

// Year returns a note's own year. It is false for a note without one.
func (g *Graph) Year(name string) (int, bool) {
	return g.notes[name].Year()
}

// Undated reports whether a note has no year and follows no note.
func (g *Graph) Undated(name string) bool {
	return g.undated[name]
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

// order places every note: dated ones by year, each undated one right after
// the note it follows, and undated ones that follow no note last.
func (g *Graph) order() {
	type item struct {
		name  string
		verse []int
	}

	var dated, undated []item

	// followers holds the undated notes that follow each note.
	followers := map[string][]string{}

	for name, n := range g.notes {
		i := item{name: name, verse: firstVerse(n)}
		if _, ok := n.Year(); ok {
			dated = append(dated, i)

			continue
		}

		undated = append(undated, i)
	}

	byVerse := func(x, y item) int {
		return cmp.Or(slices.Compare(x.verse, y.verse), cmp.Compare(x.name, y.name))
	}

	slices.SortFunc(dated, func(x, y item) int {
		xYear, _ := g.notes[x.name].Year()
		yYear, _ := g.notes[y.name].Year()

		return cmp.Or(cmp.Compare(xYear, yYear), byVerse(x, y))
	})
	slices.SortFunc(undated, byVerse)

	for _, i := range undated {
		for _, before := range g.links(i.name, "follows") {
			followers[before] = append(followers[before], i.name)
		}
	}

	g.position = make(map[string]int, len(g.notes))
	g.undated = map[string]bool{}
	visited := map[string]bool{}

	var place func(name string)

	place = func(name string) {
		if visited[name] {
			return
		}

		visited[name] = true

		if year, ok := g.notes[name].Year(); ok {
			for _, before := range g.links(name, "follows") {
				if other, ok := g.notes[before].Year(); ok && other == year {
					place(before)
				}
			}
		}

		g.position[name] = len(g.position)

		for _, after := range followers[name] {
			place(after)
		}
	}

	for _, i := range dated {
		place(i.name)
	}

	// Undated notes that follow no note, then any loops.
	placed := len(g.position)

	for _, i := range undated {
		if !slices.ContainsFunc(g.links(i.name, "follows"), func(before string) bool {
			_, ok := g.notes[before]

			return ok
		}) {
			place(i.name)
		}
	}

	for _, i := range undated {
		place(i.name)
	}

	for name, p := range g.position {
		if p >= placed {
			g.undated[name] = true
		}
	}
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
