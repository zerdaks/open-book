// Package write writes a chapter's notes from the sources and the agent's
// decisions.
//
// The decisions say which word of a verse links to which entity, what each
// note is called, and which of the sources' values to follow. Every value
// comes from the sources through a fixed formatting rule, so the same sources
// and decisions always give the same notes. What no decision covers is left
// out of the notes and listed.
package write

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/sources"
	"github.com/zerdaks/open-book/internal/vault"
)

// Result is what writing a chapter changes in the vault.
type Result struct {
	// Files lists every note of the chapter, changed or not.
	Files []File
	// Removed lists the paths of notes that now have another name.
	Removed []string
	// Undecided lists what the sources say that no decision covers, and so
	// the notes leave out.
	Undecided []string
	// Blank lists the facts the chapter's annotation notes lack.
	Blank []string
	// OneSource lists the family facts written that only one source gives.
	OneSource []string
}

// File is one note to write.
type File struct {
	// Path is the note's path within the vault, such as "people/abraham.md".
	Path     string
	Contents string
}

type writer struct {
	brief     brief.Brief
	records   records
	decisions *Decisions
	// existing holds the vault's note of each entity that has one.
	existing map[*entity]vault.Note
	// highlighted holds the vault's text of each verse the user highlighted.
	highlighted map[int]string
	undecided   []string
	written     []written
	oneSource   []string
}

// leavef records something the notes leave out.
func (w *writer) leavef(format string, args ...any) {
	w.undecided = appendNew(w.undecided, fmt.Sprintf(format, args...))
}

// Chapter writes one chapter's note, and the notes of the people, places,
// groups, events and periods it involves. notes is the vault as it is: a note
// already there keeps its body, and a chapter its highlights. It returns an
// error, and no notes, if a decision cannot be followed or a highlight kept.
func Chapter(lib *sources.Library, b brief.Brief, decisions *Decisions, notes []vault.Note) (Result, error) {
	if _, ok := decisions.verses[b.Slug]; !ok {
		return Result{}, fmt.Errorf("%w: %s has no decisions file", errDecision, b.Slug)
	}

	w := &writer{brief: b, records: newRecords(lib), decisions: decisions}

	for _, e := range decisions.entities {
		if err := w.records.check(e); err != nil {
			return Result{}, err
		}
	}

	if err := w.checkSkips(); err != nil {
		return Result{}, err
	}

	w.existing = matchNotes(decisions.entities, notes)
	w.highlighted = highlightedVerses(b.Slug, notes)

	var result Result

	chapter, err := w.chapterNote()
	if err != nil {
		return Result{}, err
	}

	result.Files = append(result.Files, chapter)

	renamed := map[string]*entity{}

	for _, e := range decisions.entities {
		if n, ok := w.existing[e]; ok && n.Path != e.path() {
			renamed[n.Name] = e
		}
	}

	written := map[string]bool{}

	for _, e := range w.entitiesToWrite(renamed) {
		contents, err := w.annotation(e, w.existing[e].Body)
		if err != nil {
			return Result{}, err
		}

		result.Files = append(result.Files, File{Path: e.path(), Contents: contents})
		written[e.path()] = true
	}

	for _, name := range sortedKeys(renamed) {
		if old := w.existing[renamed[name]].Path; !written[old] {
			result.Removed = append(result.Removed, old)
		}
	}

	w.listStaleChapters(renamed, notes)

	result.Undecided = w.undecided
	result.Blank = blanks(w.written)
	result.OneSource = w.oneSource

	return result, nil
}

// matchNotes finds the vault's note of each entity: by its ID in a source, or
// else by name, if the note there is not another entity's.
func matchNotes(entities []*entity, notes []vault.Note) map[*entity]vault.Note {
	matched := map[*entity]vault.Note{}
	taken := map[string]bool{}

	match := func(same func(*entity, vault.Note) bool) {
		for _, e := range entities {
			for _, n := range notes {
				_, done := matched[e]
				if !done && !taken[n.Path] && strings.HasPrefix(n.Path, folders[e.kind]+"/") && same(e, n) {
					matched[e] = n
					taken[n.Path] = true
				}
			}
		}
	}

	match(func(e *entity, n vault.Note) bool {
		if id, ok := n.Properties["theographic_id"].(string); ok && slices.Contains(e.Theographic, id) {
			return true
		}

		for name, id := range map[string]string{"tipnr_id": e.TIPNR, "wikidata": e.Wikidata} {
			if id != "" && n.Properties[name] == id {
				return true
			}
		}

		return false
	})
	match(func(e *entity, n vault.Note) bool { return n.Path == e.path() })

	return matched
}

// entitiesToWrite lists the entities the chapter involves: those its verses
// link to, its events, and the events and periods those are part of. It adds
// the existing notes the import requires to change: those with a new name,
// those that link to one, and those of the people involved's spouses and
// siblings, which name them back.
func (w *writer) entitiesToWrite(renamed map[string]*entity) []*entity {
	involved := map[*entity]bool{}

	for _, links := range w.decisions.verses[w.brief.Slug] {
		for _, l := range links {
			if l.entity != nil {
				involved[l.entity] = true
			}
		}
	}

	var addEvents func(ids []string)

	addEvents = func(ids []string) {
		for _, id := range ids {
			if e := w.decisions.find(id, event, period); e != nil && !involved[e] {
				involved[e] = true

				for _, record := range pick(w.records.events, e.Theographic) {
					addEvents(record.PartOf)
				}
			}
		}
	}

	for _, e := range w.brief.TheographicEvents {
		addEvents([]string{e.ID})
	}

	for e, n := range w.existing {
		if n.Path != e.path() || slices.ContainsFunc(n.Links, func(l vault.Link) bool {
			return l.In == vault.InProperty && renamed[l.Target] != nil
		}) {
			involved[e] = true
		}
	}

	relatives := map[*entity]bool{}

	for e := range involved {
		if e.kind != person {
			continue
		}

		for _, c := range append(w.records.spouses(e), w.records.siblings(e)...) {
			other := w.decisions.find(c.id, person)
			if _, exists := w.existing[other]; other != nil && exists {
				relatives[other] = true
			}
		}
	}

	return slices.DeleteFunc(slices.Clone(w.decisions.entities), func(e *entity) bool {
		return !involved[e] && !relatives[e]
	})
}

// listStaleChapters lists the other chapters that link to a note's old name.
func (w *writer) listStaleChapters(renamed map[string]*entity, notes []vault.Note) {
	for _, n := range notes {
		if !n.IsChapter() || n.Name == w.brief.Slug {
			continue
		}

		for _, l := range n.Links {
			if e := renamed[l.Target]; e != nil {
				w.leavef("%s: links to %s, which is now %s: run openbook write %s", n.Name, l.Target, e.slug, n.Name)
			}
		}
	}
}

// chapterNote writes the chapter's note: its verses, with the names the
// decisions link and the words the user highlighted, then its
// cross-references.
func (w *writer) chapterNote() (File, error) {
	book, _, err := brief.ParseChapter(w.brief.Slug)
	if err != nil {
		return File{}, err
	}

	decided := w.decisions.verses[w.brief.Slug]
	numbers := make(map[int]bool, len(w.brief.Verses))

	var body strings.Builder

	for _, v := range w.brief.Verses {
		numbers[v.Number] = true

		text, verseErr := w.verse(v, decided[v.Number])
		if verseErr != nil {
			return File{}, verseErr
		}

		if old, ok := w.highlighted[v.Number]; ok {
			if text, verseErr = highlight(text, old); verseErr != nil {
				return File{}, fmt.Errorf("%s: verse %d: %w", w.brief.Slug, v.Number, verseErr)
			}
		}

		fmt.Fprintf(&body, "\n%d %s %s\n", v.Number, text, vault.VerseBlockID(v.Number))
	}

	for _, n := range sortedKeys(decided) {
		if !numbers[n] {
			return File{}, fmt.Errorf("%w: %s has no verse %d", errDecision, w.brief.Slug, n)
		}
	}

	for _, n := range sortedKeys(w.highlighted) {
		if !numbers[n] {
			return File{}, fmt.Errorf("%w: %s no longer has verse %d", errHighlight, w.brief.Slug, n)
		}
	}

	body.WriteString(w.crossReferences())

	contents, err := note([]property{{"aliases", list([]string{w.brief.Name}, text)}}, body.String())

	return File{Path: fmt.Sprintf("bible/%s/%s.md", book.Slug(), w.brief.Slug), Contents: contents}, err
}

// crossReferences lists the chapter's cross-references by verse, each with its
// score, in the brief's order: the highest score first.
func (w *writer) crossReferences() string {
	var b strings.Builder

	for _, v := range w.brief.Verses {
		var links []string

		for _, c := range v.CrossReferences {
			// The conventions list only verses of other chapters.
			if c.To.Book != c.From.Book || c.To.Chapter != c.From.Chapter {
				links = append(links, fmt.Sprintf("%s (%d)", verseLink(c.To, c.ToEnd), c.Votes))
			}
		}

		if len(links) > 0 {
			fmt.Fprintf(&b, "- Verse %d: %s\n", v.Number, strings.Join(links, ", "))
		}
	}

	if b.Len() == 0 {
		return ""
	}

	return "\n## " + vault.CrossReferencesHeading + "\n\n" + b.String()
}

// span is the part of a verse a decision covers.
type span struct{ start, end int }

// verse writes one verse's text with its links, each on the next use of its
// word after the link before it.
func (w *writer) verse(v brief.Verse, links []link) (string, error) {
	var b strings.Builder

	decided := make([]span, 0, len(links))
	last := 0

	for _, l := range links {
		found := wordsIn(v.Text[last:], l.text)
		if len(found) == 0 {
			return "", fmt.Errorf("%w: %s: verse %d has no %q after %q: list the links in the verse's order",
				errDecision, w.brief.Slug, v.Number, l.text, v.Text[:last])
		}

		at := span{last + found[0].start, last + found[0].end}

		b.WriteString(v.Text[last:at.start])

		if l.entity != nil {
			fmt.Fprintf(&b, "[[%s|%s]]", l.entity.slug, l.text)
		} else {
			b.WriteString(l.text)
		}

		decided = append(decided, at)
		last = at.end
	}

	b.WriteString(v.Text[last:])

	w.listUndecidedWords(v, links, decided)
	w.listUndecidedRecords(v, links)

	return b.String(), nil
}

// wordsIn finds every use of words in s that is not part of a longer word.
func wordsIn(s, words string) []span {
	var found []span

	for from := 0; ; {
		i := strings.Index(s[from:], words)
		if i < 0 {
			return found
		}

		at := span{from + i, from + i + len(words)}
		before, _ := utf8.DecodeLastRuneInString(s[:at.start])
		after, _ := utf8.DecodeRuneInString(s[at.end:])

		if !unicode.IsLetter(before) && !unicode.IsLetter(after) {
			found = append(found, at)
		}

		from = at.end
	}
}

// listUndecidedWords lists the uses of a word the verse links elsewhere that
// have no decision of their own, such as a second "Abram".
func (w *writer) listUndecidedWords(v brief.Verse, links []link, decided []span) {
	for _, l := range links {
		for _, use := range wordsIn(v.Text, l.text) {
			if !slices.ContainsFunc(decided, func(d span) bool { return use.start < d.end && d.start < use.end }) {
				w.leavef("verse %d: another %q is not decided: link it, or give it ~", v.Number, l.text)
			}
		}
	}
}

// checkSkips returns an error if a skip names an ID no source has, which
// would skip nothing.
func (w *writer) checkSkips() error {
	fail := func(chapter, id string) error {
		return fmt.Errorf("%w: %s: skips %s, which no source has", errDecision, chapter, id)
	}

	for _, id := range sortedKeys(w.decisions.everywhere) {
		if !w.records.has(id) {
			return fail(w.decisions.everywhere[id], id)
		}
	}

	for _, chapter := range sortedKeys(w.decisions.skips) {
		for _, id := range sortedKeys(w.decisions.skips[chapter]) {
			if !w.records.has(id) {
				return fail(chapter, id)
			}
		}
	}

	return nil
}

// listUndecidedRecords lists the entities the sources record in a verse that
// it neither links to nor skips.
func (w *writer) listUndecidedRecords(v brief.Verse, links []link) {
	covered := func(id string) bool {
		return w.decisions.everywhere[id] != "" || slices.Contains(w.decisions.skips[w.brief.Slug][id], v.Number) ||
			slices.ContainsFunc(links, func(l link) bool {
				return l.entity != nil && slices.Contains(l.entity.ids(), id)
			})
	}

	for _, n := range v.Names {
		if !covered(n.ID) {
			w.leavef("verse %d: %s records %q, %s", v.Number, tipnrSource, n.Form, n.ID)
		}
	}

	for _, id := range slices.Concat(v.TheographicPeople, v.TheographicPlaces) {
		if !covered(id) {
			w.leavef("verse %d: %s records %s", v.Number, theographicSource, w.records.label(id))
		}
	}

	for _, id := range v.AncientPlaces {
		if !covered(id) {
			w.leavef("verse %d: %s records %s", v.Number, geocodingSource, w.records.label(id))
		}
	}

	for _, id := range v.TheographicEvents {
		if !covered(id) && w.decisions.find(id, event, period) == nil {
			w.leavef("verse %d: %s records the event %s", v.Number, theographicSource, w.records.label(id))
		}
	}
}
