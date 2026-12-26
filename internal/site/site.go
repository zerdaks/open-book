// Package site writes the reading site's pages from the vault, as plain
// Markdown for Astro to render with its layouts. The only HTML in them is the
// <mark> of a highlight, which Markdown has no form for.
package site

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/zerdaks/open-book/internal/graph"
	"github.com/zerdaks/open-book/internal/legacybrief"
	"github.com/zerdaks/open-book/internal/library"
	"github.com/zerdaks/open-book/internal/vault"
)

// Page is one page of the site.
type Page struct {
	// Path is the page's path under site/src/pages, such as
	// "bible/genesis/12.md".
	Path string
	// Contents is the page's Markdown, front matter included.
	Contents string
}

// Layouts the pages use, in site/src/layouts.
const (
	chapterLayout = "Chapter.astro"
	entryLayout   = "Entry.astro"
	pageLayout    = "Page.astro"
	listLayout    = "List.astro"
)

// Pages returns every page of the site: one per chapter and per annotation,
// the index, the credits page and a list of each kind of entry, written from credits, the contents of CREDITS.md.
func Pages(notes []vault.Note, credits string) ([]Page, error) {
	s, err := newSite(notes)
	if err != nil {
		return nil, err
	}

	chapters, err := s.chapters()
	if err != nil {
		return nil, err
	}

	pages := make([]Page, 0, len(notes)+2)

	for i, c := range chapters {
		var previous, next *vault.Note
		if i > 0 {
			previous = &chapters[i-1]
		}

		if i < len(chapters)-1 {
			next = &chapters[i+1]
		}

		pages = append(pages, s.chapterPage(c, previous, next))
	}

	for _, n := range notes {
		if !n.IsChapter() && !isBorder(n) {
			pages = append(pages, s.entryPage(n))
		}
	}

	index, err := s.indexPage(chapters)
	if err != nil {
		return nil, err
	}

	pages = append(pages, index, creditsPage(credits))
	pages = append(pages, s.listPages()...)

	return pages, nil
}

// site holds the vault's notes, looked up by name, and the kinds its maps
// draw places as.
type site struct {
	notes  []vault.Note
	byName map[string]vault.Note
	graph  *graph.Graph
	kinds  []placeKind
}

func newSite(notes []vault.Note) (site, error) {
	byName := make(map[string]vault.Note, len(notes))
	for _, n := range notes {
		byName[n.Name] = n
	}

	g, err := graph.New(notes)
	if err != nil {
		return site{}, fmt.Errorf("site: %w", err)
	}

	kinds, err := loadKinds(kindsYAML)
	if err != nil {
		return site{}, fmt.Errorf("site: %w", err)
	}

	return site{notes: notes, byName: byName, graph: g, kinds: kinds}, nil
}

// chapters returns the chapter notes in canonical order.
func (s site) chapters() ([]vault.Note, error) {
	type ordered struct {
		note    vault.Note
		book    int
		chapter int
	}

	books := make(map[string]int, len(library.Books))
	for i, b := range library.Books {
		books[b.OSIS] = i
	}

	var list []ordered

	for _, n := range s.notes {
		if !n.IsChapter() {
			continue
		}

		book, chapter, err := legacybrief.ParseChapter(n.Name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n.Path, err)
		}

		list = append(list, ordered{note: n, book: books[book.OSIS], chapter: chapter})
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].book != list[j].book {
			return list[i].book < list[j].book
		}

		return list[i].chapter < list[j].chapter
	})

	chapters := make([]vault.Note, len(list))
	for i, o := range list {
		chapters[i] = o.note
	}

	return chapters, nil
}

// pagePath returns the path of a note's page, which mirrors its path in the
// vault, such as "people/abraham.md". A chapter's leaves out the book its note's
// name repeats: "bible/genesis/12.md" for the note genesis-12.
func pagePath(n vault.Note) string {
	if n.IsChapter() {
		if book, chapter, err := legacybrief.ParseChapter(n.Name); err == nil {
			return fmt.Sprintf("bible/%s/%d.md", book.Slug(), chapter)
		}
	}

	return n.Path
}

// address returns the site address of a note's page, such as
// "/people/abraham/" or "/bible/genesis/12/".
func address(n vault.Note) string {
	return "/" + strings.TrimSuffix(pagePath(n), ".md") + "/"
}

// title returns a note's readable name: the first of its aliases, or its name.
func title(n vault.Note) string {
	if aliases, ok := n.Properties["aliases"].([]any); ok && len(aliases) > 0 {
		if s, ok := aliases[0].(string); ok && s != "" {
			return s
		}
	}

	return n.Name
}

// pageLink is a link to another page, as front matter holds it.
type pageLink struct {
	Title string `json:"title"`
	Href  string `json:"href"`
}

// frontMatter writes a page's front matter. Each value is written as JSON,
// which YAML reads as is.
func frontMatter(file, layout string, fields ...field) string {
	var b strings.Builder

	b.WriteString("---\n")

	depth := strings.Count(file, "/")
	writeField(&b, field{"layout", strings.Repeat("../", depth+1) + "layouts/" + layout})

	for _, f := range fields {
		writeField(&b, f)
	}

	b.WriteString("---\n")

	return b.String()
}

// field is one front matter property.
type field struct {
	name  string
	value any
}

func writeField(b *strings.Builder, f field) {
	value, err := json.Marshal(f.value)
	if err != nil {
		// Only values that always marshal are written.
		panic(err)
	}

	fmt.Fprintf(b, "%s: %s\n", f.name, value)
}

// noText stands in for a verse the translation numbers but leaves out, such as
// Matthew 17:21.
const noText = "*Not in the Berean Standard Bible's text.*"

// chapterPage writes one chapter: its verses as paragraphs starting with their
// number, names linked, each after the list that is its margin note: the
// periods, events and cross-references that concern it.
func (s site) chapterPage(c vault.Note, previous, next *vault.Note) Page {
	chapterPath := pagePath(c)
	fields := []field{{"title", title(c)}, {"description", chapterDescription(c)}}

	if previous != nil {
		fields = append(fields, field{"previous", pageLink{title(*previous), address(*previous)}})
	}

	if next != nil {
		fields = append(fields, field{"next", pageLink{title(*next), address(*next)}})
	}

	notes := s.marginNotes(c)

	var b strings.Builder

	b.WriteString(frontMatter(chapterPath, chapterLayout, fields...))

	for _, v := range c.Verses {
		if note := notes[v.Number].list(); note != "" {
			b.WriteString("\n" + note)
		}

		b.WriteString("\n")

		// The verse number links to the verse, so a reader can copy its link.
		if v.Number > 0 {
			fmt.Fprintf(&b, "[**%d**](#v%d) ", v.Number, v.Number)
		}

		text := s.verseText(v.Text)
		if text == "" {
			text = noText
		}

		// The verse's ID, such as "v12", which links to it end with.
		if v.Number > 0 {
			text += fmt.Sprintf(" {#v%d}", v.Number)
		}

		b.WriteString(text + "\n")
	}

	return Page{Path: chapterPath, Contents: b.String()}
}

// wikilink matches the links the conventions use in verse text, such as
// [[abraham|Abram]] or [[genesis-12#^v1|Genesis 12:1]].
var wikilink = regexp.MustCompile(`\[\[([^\[\]|#]+)(?:#([^\[\]|]*))?(?:\|([^\[\]]*))?\]\]`)

// verseText converts a verse's text to Markdown: each link to a note in the
// vault becomes a link to its page, with its display text, and a link to a
// note not yet in the vault becomes its display text. Highlights are marked.
func (s site) verseText(text string) string {
	return highlight.ReplaceAllString(s.convertLinks(text, escape), "<mark>$1</mark>")
}

// highlight matches a highlight in verse text, which may hold links.
var highlight = regexp.MustCompile(vault.HighlightMark + "(.+?)" + vault.HighlightMark)

// convertLinks links each wikilink in text to its page, and passes the text
// between them through plain.
func (s site) convertLinks(text string, plain func(string) string) string {
	return replaceLinks(text, plain, s.link)
}

// replaceLinks writes each wikilink in text with write, given its target, its
// fragment and its display text, and the text between them with plain.
func replaceLinks(text string, plain func(string) string, write func(target, fragment, display string) string) string {
	var b strings.Builder

	last := 0

	for _, m := range wikilink.FindAllStringSubmatchIndex(text, -1) {
		b.WriteString(plain(text[last:m[0]]))

		target := text[m[2]:m[3]]
		fragment := ""

		if m[4] >= 0 {
			fragment = text[m[4]:m[5]]
		}

		display := target
		if m[6] >= 0 {
			display = text[m[6]:m[7]]
		}

		b.WriteString(write(target, fragment, display))

		last = m[1]
	}

	b.WriteString(plain(text[last:]))

	return b.String()
}

// link writes a link to a note, and to a verse in it if fragment is a verse
// block ID such as "^v8". A note not in the vault has no page, so its link is
// written as its display text.
func (s site) link(target, fragment, display string) string {
	n, ok := s.byName[target]
	if !ok {
		return escape(display)
	}

	href := address(n)
	if block, isBlock := strings.CutPrefix(fragment, "^"); isBlock && block != "" {
		href += "#" + block
	}

	return "[" + escape(display) + "](" + href + ")"
}

// markdownSpecial lists the characters escaped in text so that Markdown
// reads them as text, never as formatting, HTML or attributes such as {#v12}.
const markdownSpecial = "\\`*_[]<>&~{}"

// escape returns text with Markdown's special characters escaped.
func escape(text string) string {
	var b strings.Builder

	for _, r := range text {
		if strings.ContainsRune(markdownSpecial, r) {
			b.WriteByte('\\')
		}

		b.WriteRune(r)
	}

	return b.String()
}

// verseRange matches the end of a verse reference's display text, such as
// ":1" or ":1–5".
var verseRange = regexp.MustCompile(`:(\d+)(?:[–-](\d+))?$`)

// span reads the verses a verse link covers in its own chapter: its first
// verse from its block ID, and its last from its display text, such as
// "Genesis 12:1–5". A display text that names no range covers one verse.
func span(l vault.Link) (int, int, bool) {
	first, err := strconv.Atoi(strings.TrimPrefix(l.Block, "v"))
	if err != nil || first < 1 {
		return 0, 0, false
	}

	last := first

	if m := verseRange.FindStringSubmatch(l.Text); m != nil && m[2] != "" {
		if end, err := strconv.Atoi(m[2]); err == nil && end > first {
			last = end
		}
	}

	return first, last, true
}

// marginNote is what stands in the margin beside one verse.
type marginNote struct {
	// markers links the verse's periods, then its events.
	markers []string
	// refs holds its cross-references, highest score first.
	refs []crossReference
}

// crossReference is one cross-reference, as Markdown, and its score.
type crossReference struct {
	text, score string
}

// withScore returns the cross-reference followed by its score.
func (c crossReference) withScore(format string) string {
	if c.score == "" {
		return c.text
	}

	return c.text + fmt.Sprintf(format, c.score)
}

// Cross-references a margin note shows before its full list is opened: fewer
// where periods or events already take the room beside a short verse.
const (
	shownAlone       = 3
	shownWithMarkers = 1
)

// list writes the note as a Markdown list. When it does not show every
// cross-reference, its last item counts the others, such as "+12", and holds
// the full list with their scores.
func (n marginNote) list() string {
	var b strings.Builder

	for _, m := range n.markers {
		b.WriteString("- " + m + "\n")
	}

	shown := shownAlone
	if len(n.markers) > 0 {
		shown = shownWithMarkers
	}

	if len(n.refs) <= shown {
		for _, r := range n.refs {
			b.WriteString("- " + r.withScore(" (%s)") + "\n")
		}

		return b.String()
	}

	for _, r := range n.refs[:shown] {
		b.WriteString("- " + r.text + "\n")
	}

	fmt.Fprintf(&b, "- +%d\n", len(n.refs)-shown)

	for _, r := range n.refs {
		b.WriteString("  - " + r.withScore(" %s") + "\n")
	}

	return b.String()
}

// marginNotes returns a chapter's margin notes by verse number. An event is in
// the note of the first verse of each passage it covers in the chapter, and
// names the range; a period is in that of the first verse any of its events
// covers.
func (s site) marginNotes(c vault.Note) map[int]marginNote {
	events := map[int][]string{}
	periodAt := map[string]int{}

	for _, n := range s.notes {
		if isBorder(n) {
			continue // a region's page shows its borders
		}

		for _, l := range n.Links {
			if l.In != vault.InProperty || l.Property != "verses" || l.Target != c.Name {
				continue
			}

			first, last, ok := span(l)
			if !ok {
				continue
			}

			text := title(n)
			if last > first {
				text += fmt.Sprintf(" (%d–%d)", first, last)
			}

			events[first] = append(events[first], marker(text, n, "Event"))

			for _, p := range n.Links {
				if p.In != vault.InProperty || p.Property != "time_period" {
					continue
				}

				if at, seen := periodAt[p.Target]; !seen || first < at {
					periodAt[p.Target] = first
				}
			}
		}
	}

	names := make([]string, 0, len(periodAt))
	for name := range periodAt {
		names = append(names, name)
	}

	sort.Strings(names)

	notes := map[int]marginNote{}

	for _, name := range names {
		if p, ok := s.byName[name]; ok {
			note := notes[periodAt[name]]
			note.markers = append(note.markers, marker(title(p), p, "Period"))
			notes[periodAt[name]] = note
		}
	}

	for verse, list := range events {
		note := notes[verse]
		note.markers = append(note.markers, list...)
		notes[verse] = note
	}

	for _, l := range c.Links {
		if l.In != vault.InCrossReferences || l.Form != vault.Wikilink {
			continue
		}

		display := l.Text
		if display == "" {
			display = l.Target
		}

		// A chapter not yet in the vault has no page, so the reference is
		// shown unlinked, emphasised so the layout can tell it apart.
		text := "*" + escape(display) + "*"
		if _, ok := s.byName[l.Target]; ok {
			text = s.link(l.Target, "^"+l.Block, display)
		}

		note := notes[l.Verse]
		note.refs = append(note.refs, crossReference{text: text, score: l.Score})
		notes[l.Verse] = note
	}

	return notes
}

// marker links to an event's or a period's page. The kind is its tooltip, since
// otherwise only its colour tells the two apart.
func marker(text string, n vault.Note, kind string) string {
	return fmt.Sprintf("[%s](%s %q)", escape(text), address(n), kind)
}

// indexPage lists the imported chapters, which are in canonical order: each
// book's name as a heading, then its chapters' numbers. It ends with links to
// a sentence linking to the lists of entries, each with how many it holds.
func (s site) indexPage(chapters []vault.Note) (Page, error) {
	const indexPath = "index.md"

	var b strings.Builder

	b.WriteString(frontMatter(indexPath, pageLayout,
		field{"title", "Chapters"},
		field{"headTitle", "Open Book: the Bible with its people, places and events"},
		field{"description", "Read the Bible with its people, places, groups, events, periods and " +
			"cross-references shown beside the text."},
	))

	if len(chapters) == 0 {
		b.WriteString("\nNo chapters have been imported yet.\n")
	}

	var current string

	for _, c := range chapters {
		book, chapter, err := legacybrief.ParseChapter(c.Name)
		if err != nil {
			return Page{}, fmt.Errorf("%s: %w", c.Path, err)
		}

		if book.OSIS != current {
			fmt.Fprintf(&b, "\n## %s\n\n", book.Name())

			current = book.OSIS
		}

		fmt.Fprintf(&b, "- [%d](%s)\n", chapter, address(c))
	}

	entries := map[string]int{}

	for _, n := range s.notes {
		if folder, _, ok := strings.Cut(n.Path, "/"); ok && !n.IsChapter() {
			entries[folder]++
		}
	}

	links := make([]string, 0, len(lists))

	for _, l := range lists {
		name := l.many
		if entries[l.folder] == 1 {
			name = l.one
		}

		links = append(links, fmt.Sprintf("[%d %s](/%s/)", entries[l.folder], name, l.folder))
	}

	last := len(links) - 1
	fmt.Fprintf(&b, "\nBrowse %s and %s.\n", strings.Join(links[:last], ", "), links[last])

	return Page{Path: indexPath, Contents: b.String()}, nil
}

// creditsPage writes CREDITS.md as the credits page, its first heading
// becoming the page's title.
func creditsPage(credits string) Page {
	const creditsPath = "credits.md"

	pageTitle := "Credits"
	body := strings.ReplaceAll(credits, "\r\n", "\n")

	if first, rest, ok := strings.Cut(body, "\n"); ok && strings.HasPrefix(first, "# ") {
		pageTitle = strings.TrimPrefix(first, "# ")
		body = rest
	}

	front := frontMatter(creditsPath, pageLayout,
		field{"title", pageTitle},
		field{"description", "The sources Open Book is built from, with their authors, licences and links."},
	)

	return Page{Path: creditsPath, Contents: front + "\n" + strings.TrimLeft(body, "\n")}
}
