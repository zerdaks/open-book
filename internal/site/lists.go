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
	// items writes the list's lines from its entries.
	items func(s site, entries []vault.Note) []string
}

// lists are the pages that list the entries of each kind, in the order the
// home page links to them.
var lists = []list{
	{"people", "People", "No people", "Every person in Open Book, the most named first.",
		countedIntro, site.counted},
	{"places", "Places", "No places", "Every place in Open Book, the most named first.",
		countedIntro, site.counted},
	{"groups", "Groups", "No groups", "Every group in Open Book, by name.",
		"", site.byTitle},
	{"events", "Events", "No events", "Every event in Open Book, in order of date.",
		datedIntro, site.timelineList},
	{"periods", "Periods", "No periods", "Every period in Open Book, in order of date.",
		datedIntro, site.timelineList},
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
		front := frontMatter(listPath, pageLayout, field{"title", l.title}, field{"description", l.description})

		entries := byFolder[l.folder]
		if len(entries) == 0 {
			pages = append(pages, Page{Path: listPath, Contents: front + "\n" + l.none + " have been imported yet.\n"})

			continue
		}

		blocks := []string{strings.Join(l.items(s, entries), "\n")}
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

// counted lists people or places, the most named first, then by name; those
// without a count come last, by name.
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
			verses := "verses"
			if count == 1 {
				verses = "verse"
			}

			item += fmt.Sprintf(" _named in %d %s_", count, verses)
		}

		items = append(items, item)
	}

	return items
}

// byTitle lists entries by name.
func (s site) byTitle(entries []vault.Note) []string {
	slices.SortFunc(entries, byName)

	items := make([]string, 0, len(entries))
	for _, n := range entries {
		items = append(items, "- "+s.link(n.Name, "", title(n)))
	}

	return items
}

// byName orders notes by their readable names, then by their note names.
func byName(x, y vault.Note) int {
	return cmp.Or(cmp.Compare(strings.ToLower(title(x)), strings.ToLower(title(y))), cmp.Compare(x.Name, y.Name))
}

// timelineList lists events or periods in order of date, each with its date
// when known. An event that is part of another imported event comes under it.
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

	var items []string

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
		write(name, 0)
	}

	return items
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
