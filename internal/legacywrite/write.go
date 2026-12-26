// Package legacywrite writes a chapter's notes from the sources and the agent's
// decisions.
//
// The decisions say which word of a verse links to which entity, what each
// note is called, and which of the sources' values to follow. Every value
// comes from the sources through a fixed formatting rule, so the same sources
// and decisions always give the same notes. What no decision covers is left
// out of the notes and listed.
package legacywrite

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zerdaks/open-book/internal/legacybrief"
	"github.com/zerdaks/open-book/internal/library"
	"github.com/zerdaks/open-book/internal/vault"
)

// Result is what writing a chapter changes in the vault.
type Result struct {
	// Files lists every note of the chapter, changed or not.
	Files []File
	// Undecided lists what the sources say that no decision covers, and so
	// the notes leave out.
	Undecided []string
	// Blank lists the facts the chapter's annotation notes lack.
	Blank []string
	// OneSource lists the family facts written that only one source gives.
	OneSource []string
	// Linked lists the place IDs a decision repeats or overrides from the links.
	Linked []string
}

// File is one note to write.
type File struct {
	// Path is the note's path within the vault, such as "people/abraham.md".
	Path     string
	Contents string
}

type writer struct {
	brief     legacybrief.Brief
	records   records
	decisions *Decisions
	// existing holds the vault's note of each entity that has one.
	existing map[*entity]vault.Note
	// highlighted holds the vault's text of each verse the user highlighted.
	highlighted map[int]string
	undecided   []string
	written     []written
	oneSource   []string
	linked      []string
}

// leavef records something the notes leave out.
func (w *writer) leavef(format string, args ...any) {
	w.undecided = appendNew(w.undecided, fmt.Sprintf(format, args...))
}

// Chapter writes one chapter's note, and the notes of the people, places,
// groups, events and periods it involves. notes is the vault as it is: a note
// already there keeps its body, and a chapter its highlights. It returns an
// error, and no notes, if a decision cannot be followed or a highlight kept.
func Chapter(lib *library.Library, b legacybrief.Brief, decisions *Decisions, notes []vault.Note) (Result, error) {
	if _, ok := decisions.verses[b.Slug]; !ok {
		return Result{}, fmt.Errorf("%w: %s has no decisions file", errDecision, b.Slug)
	}

	w := &writer{brief: b, records: newRecords(lib), decisions: decisions}
	w.linkPlaces()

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

	// A note is never renamed: a shared name is qualified on its first import.
	for _, e := range decisions.entities {
		if n, ok := w.existing[e]; ok && n.Path != e.path() {
			return Result{}, fmt.Errorf("%w: %s: %q's note is %s, but the decisions name it %s",
				errDecision, e.chapter, e.name, n.Path, e.path())
		}
	}

	var result Result

	chapter, err := w.chapterNote()
	if err != nil {
		return Result{}, err
	}

	result.Files = append(result.Files, chapter)

	for _, e := range w.entitiesToWrite() {
		contents, err := w.annotation(e, w.existing[e].Body)
		if err != nil {
			return Result{}, err
		}

		result.Files = append(result.Files, File{Path: e.path(), Contents: contents})
	}

	result.Undecided = w.undecided
	result.Blank = blanks(w.written)
	result.OneSource = w.oneSource
	result.Linked = w.linked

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
		if ids, ok := n.Properties["theographic_id"].([]any); ok {
			for _, id := range ids {
				if s, ok := id.(string); ok && slices.Contains(e.Theographic, s) {
					return true
				}
			}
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
// the existing notes of the people involved's spouses and siblings, which name
// them back.
func (w *writer) entitiesToWrite() []*entity {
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

	// An event Theographic lacks is in every chapter its passage touches.
	book, number, _ := legacybrief.ParseChapter(w.brief.Slug) // ReadDecisions has read the slug
	for _, e := range w.decisions.entities {
		if slices.ContainsFunc(e.passage, func(r verseRange) bool { return r.touches(book.OSIS, number) }) {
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

// chapterNote writes the chapter's note: its verses, with the names the
// decisions link and the words the user highlighted, then its
// cross-references.
func (w *writer) chapterNote() (File, error) {
	book, _, err := legacybrief.ParseChapter(w.brief.Slug)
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
func (w *writer) verse(v legacybrief.Verse, links []link) (string, error) {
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
func (w *writer) listUndecidedWords(v legacybrief.Verse, links []link, decided []span) {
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
func (w *writer) listUndecidedRecords(v legacybrief.Verse, links []link) {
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
