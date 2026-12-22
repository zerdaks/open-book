package site

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/vault"
)

// kinds maps each annotation folder to what its notes are.
var kinds = map[string]string{
	"people": "Person", "places": "Place", "groups": "Group", "events": "Event", "periods": "Period",
}

// fact is one relationship of an entry, named as the note schemas name it.
type fact struct {
	name string
	// from holds the properties it is worked out from, or none if it is stored.
	from []string
	// of returns the names of the notes it holds.
	of func(s site, n vault.Note) []string
}

// stored reads a relationship from the entry's own note.
func stored(property string) fact {
	return fact{property, nil, func(_ site, n vault.Note) []string { return linked(n, property) }}
}

// linked returns the names a note's property links to.
func linked(n vault.Note, property string) []string {
	var names []string

	for _, l := range n.Links {
		if l.In == vault.InProperty && l.Property == property {
			names = append(names, l.Target)
		}
	}

	return names
}

// derived reads a relationship from the notes that name the entry.
func derived(name string, from ...string) fact {
	return fact{name, from, func(s site, n vault.Note) []string { return s.graph.LinkedBy(n.Name, from...) }}
}

// facts lists the relationships an entry can have, in the order shown.
var facts = []fact{
	stored("father"),
	stored("mother"),
	stored("spouse"),
	{"sibling", nil, func(s site, n vault.Note) []string { return s.graph.Siblings(n.Name) }},
	derived("children", "father", "mother"),
	stored("place_of_birth"),
	stored("place_of_death"),
	stored("member_of"),
	derived("members", "member_of"),
	stored("located_in"),
	derived("contains", "located_in"),
	stored("said_to_be_the_same_as"),
	derived("born_here", "place_of_birth"),
	derived("died_here", "place_of_death"),
	stored("participant"),
	stored("location"),
	stored("time_period"),
	stored("part_of"),
	derived("has_parts", "part_of"),
	stored("follows"),
	derived("followed_by", "follows"),
}

// entryPage writes the page of one person, place, group, event or period: its
// facts, the text its note holds, its family tree or timeline, and its events,
// verses and sources.
func (s site) entryPage(n vault.Note) Page {
	entryPath := pagePath(n)
	folder, _, _ := strings.Cut(n.Path, "/")

	about := "**" + kinds[folder] + "**"
	if aliases := texts(n, "aliases"); len(aliases) > 1 {
		about += " Also called " + escape(strings.Join(aliases[1:], ", "))
	}

	blocks := []string{about}

	if rows := s.facts(n); len(rows) > 0 {
		blocks = append(blocks, strings.Join(rows, "\n"))
	}

	if body := strings.TrimSpace(n.Body); body != "" {
		blocks = append(blocks, s.convertLinks(body, func(text string) string { return text }))
	}

	section := func(heading string, lines []string, separator string) {
		if len(lines) > 0 {
			blocks = append(blocks, "## "+heading, strings.Join(lines, separator))
		}
	}

	if folder == "people" {
		section("Family tree", s.tree(n), "\n")
	}

	section("Events", s.events(n), "\n")
	section("Verses", s.verses(n), ", ")

	if folder == "events" || folder == "periods" {
		section("Timeline", s.timeline(n), "\n")
	}

	section("Mentioned in", s.mentions(n), "\n")

	sources := texts(n, "sources")

	from := make([]string, 0, len(sources))
	for _, source := range sources {
		from = append(from, "["+escape(source)+"](/credits/)")
	}

	section("Sources", from, ", ")

	front := frontMatter(entryPath, entryLayout, append([]field{
		{"title", title(n)},
		{"description", title(n) + ": facts, relationships and verses."},
		// Its kind, such as "places", which gives its colour and its list.
		{"type", folder},
	}, mapFields(n)...)...)

	return Page{Path: entryPath, Contents: front + "\n" + strings.Join(blocks, "\n\n") + "\n"}
}

// coordinates returns a place's latitude and longitude.
func coordinates(n vault.Note) ([]any, bool) {
	at, ok := n.Properties["coordinate_location"].([]any)

	return at, ok && len(at) == 2
}

// kind returns the one kind a place's map shows. A place that is a settlement
// among other kinds is shown as one. "special" marks a name OpenBible.info
// handles differently, which is no kind of place.
func kind(n vault.Note) string {
	types := texts(n, "place_type")

	for _, first := range []string{"settlement", "region"} {
		if slices.Contains(types, first) {
			return first
		}
	}

	for _, t := range types {
		if t != "special" {
			return t
		}
	}

	return ""
}

// mapFields returns what a place's page shows of its map: that it has one, and
// the type and certainty words in the map's bar. Everything the map draws is
// in places.json.
func mapFields(n vault.Note) []field {
	if _, ok := coordinates(n); !ok {
		return nil
	}

	fields := []field{{"map", true}}

	if k := kind(n); k != "" {
		fields = append(fields, field{"kind", k})
	}

	if certainty, ok := n.Properties["certainty"].(string); ok {
		fields = append(fields, field{"certainty", certainty})
	}

	return fields
}

// facts writes an entry's dates, relationships, coordinates and certainty.
func (s site) facts(n vault.Note) []string {
	var rows []string

	// A row's label is the title the note schemas give its property.
	row := func(name, value string) { rows = append(rows, "- **"+vault.Title(name)+"** "+value) }

	// A date is in the note's chronology, such as "traditional".
	dated := func(name, date string) {
		if chronology, ok := n.Properties["chronology"].(string); ok {
			date += " _" + chronology + " chronology_"
		}

		row(name, date)
	}

	if born, ok := n.Properties["date_of_birth"].(int); ok {
		dated("date_of_birth", year(born))
	}

	if died, ok := n.Properties["date_of_death"].(int); ok {
		dated("date_of_death", year(died))
	}

	if date := when(n); date != "" {
		dated("point_in_time", date) // a start and an end share its title
	}

	for _, f := range facts {
		var links []string
		for _, name := range f.of(s, n) {
			links = append(links, s.link(name, "", s.readable(name)))
		}

		if len(links) > 0 {
			row(f.name, strings.Join(links, ", "))
		}
	}

	if borders := s.borderLinks(n); len(borders) > 0 {
		row("borders", strings.Join(borders, ", "))
	}

	if at, ok := coordinates(n); ok {
		row("coordinate_location", fmt.Sprintf("%v, %v · [View map](https://www.openstreetmap.org/?mlat=%v&mlon=%v#map=8/%v/%v)",
			at[0], at[1], at[0], at[1], at[0], at[1]))
	}

	if confidence, ok := n.Properties["coordinate_confidence"].(int); ok {
		row("coordinate_confidence", fmt.Sprintf("%d out of 1000 _from OpenBible.info_", confidence))
	}

	if certainty, ok := n.Properties["certainty"].(string); ok {
		row("certainty", escape(certainty))
	}

	return rows
}

// isBorder reports whether a note is a border note, which has no page of its
// own: its region's page shows it.
func isBorder(n vault.Note) bool {
	return strings.HasPrefix(n.Path, "borders/")
}

// outline is one border description of a region, as its map draws it.
type outline struct {
	// Label names the description's verses, such as "Genesis 10:19".
	Label string `json:"label"`
	Style int    `json:"style"`
	// Coordinates lists the places' latitudes and longitudes, in the order
	// the text names them.
	Coordinates [][]any `json:"coordinates"`
}

// outlines returns a region's border descriptions in Bible order, leaving out
// any with a place that has no coordinates, since its outline cannot be drawn.
func (s site) outlines(n vault.Note) []outline {
	var outlines []outline

	for _, name := range s.graph.Borders(n.Name) {
		b := s.byName[name]
		o := outline{Label: borderLabel(b)}
		o.Style, _ = b.Properties["style"].(int)

		for _, place := range linked(b, "border_places") {
			at, ok := coordinates(s.byName[place])
			if !ok {
				o.Coordinates = nil

				break
			}

			o.Coordinates = append(o.Coordinates, at)
		}

		if len(o.Coordinates) > 0 {
			outlines = append(outlines, o)
		}
	}

	return outlines
}

// borderLinks links each of a region's border descriptions to its first verse,
// in Bible order.
func (s site) borderLinks(n vault.Note) []string {
	var links []string

	for _, name := range s.graph.Borders(n.Name) {
		b := s.byName[name]

		for _, l := range b.Links {
			if l.In == vault.InProperty && l.Property == "verses" {
				links = append(links, s.link(l.Target, "^"+l.Block, borderLabel(b)))

				break
			}
		}
	}

	return links
}

// borderLabel names a border note's verses, such as "Genesis 10:19–20".
func borderLabel(b vault.Note) string {
	var displays []string

	for _, l := range b.Links {
		if l.In == vault.InProperty && l.Property == "verses" {
			displays = append(displays, l.Text)
		}
	}

	return strings.Join(displays, ", ")
}

// events links the events of a person, place, group or period, in order.
func (s site) events(n vault.Note) []string {
	names := append(s.graph.Events(n.Name), s.graph.LinkedBy(n.Name, "time_period")...)
	items := make([]string, 0, len(names))

	for _, name := range names {
		items = append(items, "- "+s.link(name, "", s.readable(name)))
	}

	return items
}

// verses links the passages an event covers.
func (s site) verses(n vault.Note) []string {
	var links []string

	for _, l := range n.Links {
		if l.In == vault.InProperty && l.Property == "verses" {
			links = append(links, s.link(l.Target, "^"+l.Block, l.Text))
		}
	}

	return links
}

// mentions lists the verses that name an entry, its name in bold.
func (s site) mentions(n vault.Note) []string {
	appearances := s.graph.Appearances(n.Name)
	items := make([]string, 0, len(appearances))

	for _, a := range appearances {
		text := replaceLinks(vault.WithoutHighlights(a.Verse.Text), escape, func(target, _, display string) string {
			if target == n.Name {
				return "**" + escape(display) + "**"
			}

			return escape(display)
		})
		reference := fmt.Sprintf("%s:%d", title(s.byName[a.Chapter]), a.Verse.Number)
		items = append(items, "- "+s.link(a.Chapter, "^"+a.Verse.BlockID, reference)+" "+text)
	}

	return items
}

// readable returns a note's title. A note not yet in the vault has only its
// name, such as "birth-of-shem", which becomes "Birth of Shem".
func (s site) readable(name string) string {
	if n, ok := s.byName[name]; ok {
		return title(n)
	}

	words := strings.Split(name, "-")
	for i, word := range words {
		switch word {
		case "of", "in", "and", "the", "to", "son", "daughter", "city":
			if i > 0 {
				continue
			}
		}

		if word != "" {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}

	return strings.Join(words, " ")
}

// year writes a year as a reader knows it, such as "1996 BC".
func year(y int) string {
	if y < 0 {
		return fmt.Sprintf("%d BC", -y)
	}

	return fmt.Sprintf("AD %d", y)
}

// texts returns a list property's strings.
func texts(n vault.Note, property string) []string {
	var list []string

	items, _ := n.Properties[property].([]any)
	for _, item := range items {
		if s, ok := item.(string); ok {
			list = append(list, s)
		}
	}

	return list
}
