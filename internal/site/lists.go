package site

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/vault"
)

// list is one page that lists every entry of a kind.
type list struct {
	folder string
	// title names the kind in the plural, and none in the empty list's message.
	title, none string
	description string
	// intro, if any, opens the list.
	intro string
	// blocks writes the list from its entries, as Markdown blocks: lists, and
	// the headings that divide them.
	blocks func(s site, entries []vault.Note) []string
	// one and many name an entry and several in running text.
	one, many string
}

// lists are the pages that list the entries of each kind, in the order the
// home page links to them.
var lists = []list{
	{"people", "People", "No people", "Every person in Open Book, the most named first.",
		countedIntro, site.counted, "person", "people"},
	{"places", "Places", "No places", "Every place in Open Book, the most named first.",
		countedIntro, site.counted, "place", "places"},
	{"groups", "Groups", "No groups", "Every group in Open Book, by name.",
		"", site.byTitle, "group", "groups"},
	{"events", "Events", "No events", "Every event in Open Book, in order of date.",
		datedIntro, site.timelineList, "event", "events"},
	{"periods", "Periods", "No periods", "Every period in Open Book, in order of date.",
		datedIntro, site.timelineList, "period", "periods"},
}

const (
	countedIntro = "Most named first, by the number of verses that name them in the whole Bible, " +
		"according to [Theographic Bible Metadata](/credits/)."
	datedIntro = "Traditional chronology"
)

// listPages writes one page for each kind of entry.
func (s site) listPages() []Page {
	byFolder := map[string][]vault.Note{}

	for _, n := range s.notes {
		if folder, _, ok := strings.Cut(n.Path, "/"); ok && !n.IsChapter() {
			byFolder[folder] = append(byFolder[folder], n)
		}
	}

	pages := make([]Page, 0, len(lists))

	for _, l := range lists {
		listPath := l.folder + "/index.md"
		// Its kind, such as "people", which gives its colour and its order.
		front := frontMatter(listPath, listLayout,
			field{"title", l.title}, field{"description", l.description}, field{"type", l.folder})

		entries := byFolder[l.folder]
		if len(entries) == 0 {
			pages = append(pages, Page{Path: listPath, Contents: front + "\n" + l.none + " have been imported yet.\n"})

			continue
		}

		blocks := l.blocks(s, entries)
		if l.intro != "" {
			blocks = append([]string{l.intro}, blocks...)
		}

		pages = append(pages, Page{Path: listPath, Contents: front + "\n" + strings.Join(blocks, "\n\n") + "\n"})
	}

	return pages
}

// verseCount returns how many verses name a person or place in the whole Bible.
func verseCount(n vault.Note) (int, bool) {
	count, ok := n.Properties["verse_count"].(int)

	return count, ok
}

// counted lists people or places, the most named first, each with its count,
// then by name; those without a count come last, by name.
func (s site) counted(entries []vault.Note) []string {
	slices.SortFunc(entries, func(x, y vault.Note) int {
		cx, okX := verseCount(x)
		cy, okY := verseCount(y)

		if okX != okY {
			if okX {
				return -1
			}

			return 1
		}

		return cmp.Or(cmp.Compare(cy, cx), byName(x, y))
	})

	items := make([]string, 0, len(entries))

	for _, n := range entries {
		item := "- " + s.link(n.Name, "", title(n))

		if count, ok := verseCount(n); ok {
			item += fmt.Sprintf(" _%d_", count)
		}

		items = append(items, item)
	}

	return []string{strings.Join(items, "\n")}
}

// byTitle lists entries by name.
func (s site) byTitle(entries []vault.Note) []string {
	slices.SortFunc(entries, byName)

	items := make([]string, 0, len(entries))
	for _, n := range entries {
		items = append(items, "- "+s.link(n.Name, "", title(n)))
	}

	return []string{strings.Join(items, "\n")}
}

// byName orders notes by their readable names, then by their note names.
func byName(x, y vault.Note) int {
	return cmp.Or(cmp.Compare(strings.ToLower(title(x)), strings.ToLower(title(y))), cmp.Compare(x.Name, y.Name))
}

// timelineList lists events or periods in order of date, each with its date
// when known, under a heading for each century. An event that is part of
// another imported event comes under it, whatever its century.
func (s site) timelineList(entries []vault.Note) []string {
	noteType, _ := entries[0].Properties["instance_of"].(string)
	order := s.graph.Timeline(noteType)

	parts := map[string][]string{}

	var top []string

	for _, name := range order {
		if larger := s.larger(name); larger != "" {
			parts[larger] = append(parts[larger], name)
		} else {
			top = append(top, name)
		}
	}

	var (
		blocks, items []string
		heading       string
	)

	var write func(name string, depth int)
	write = func(name string, depth int) {
		item := s.link(name, "", s.readable(name))
		if date := when(s.byName[name]); date != "" {
			item = "_" + date + "_ " + item
		}

		items = append(items, strings.Repeat("  ", depth)+"- "+item)

		for _, part := range parts[name] {
			write(part, depth+1)
		}
	}

	for _, name := range top {
		if h := s.century(name, heading); h != heading {
			if len(items) > 0 {
				blocks = append(blocks, strings.Join(items, "\n"))
				items = nil
			}

			blocks = append(blocks, "## "+h)
			heading = h
		}

		write(name, 0)
	}

	return append(blocks, strings.Join(items, "\n"))
}

// century names the heading a note comes under, such as "20th century BC" or
// "Undated". An undated note that follows another keeps the current heading.
func (s site) century(name, heading string) string {
	year, ok := s.graph.Year(name)
	if !ok {
		if s.graph.Undated(name) {
			return "Undated"
		}

		return heading
	}

	if year < 0 {
		return ordinal((-year-1)/100+1) + " century BC"
	}

	return ordinal(max(year-1, 0)/100+1) + " century AD"
}

// ordinal writes a number such as 1, 2 or 11 as "1st", "2nd" or "11th".
func ordinal(n int) string {
	suffix := "th"

	switch {
	case n%100 >= 11 && n%100 <= 13:
	case n%10 == 1:
		suffix = "st"
	case n%10 == 2:
		suffix = "nd"
	case n%10 == 3:
		suffix = "rd"
	}

	return fmt.Sprintf("%d%s", n, suffix)
}

// larger returns the imported event that an event is part of, or "" when it
// has none, or when following part_of leads back to the event itself.
func (s site) larger(name string) string {
	parent := partOf(s.byName[name])
	if s.byName[parent].Properties["instance_of"] != "event" {
		return ""
	}

	seen := map[string]bool{name: true}

	for at := parent; at != ""; at = partOf(s.byName[at]) {
		if seen[at] {
			return ""
		}

		seen[at] = true
	}

	return parent
}

// partOf returns the event a note says it is part of, or "".
func partOf(n vault.Note) string {
	if larger := linked(n, "part_of"); len(larger) > 0 {
		return larger[0]
	}

	return ""
}
