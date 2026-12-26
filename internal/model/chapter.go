package model

import "strings"

// highlightMark opens and closes a highlight, such as "==a city==".
const highlightMark = "=="

type Chapter struct {
	Aliases Aliases     `yaml:"aliases,omitempty"`
	Text    ChapterText `validate:"-"             yaml:"-"`
}

type ChapterText struct {
	Source          string // as written
	Verses          []Verse
	CrossReferences []CrossReference
}

// RelatedTo returns the verse's cross-references.
func (t ChapterText) RelatedTo(verse Verse) []CrossReference {
	var related []CrossReference

	for _, reference := range t.CrossReferences {
		if reference.Verse == verse.Number {
			related = append(related, reference)
		}
	}

	return related
}

type Verse struct {
	Number string
	ID     string // such as "v1"
	Text   string
	Links  []Link
}

// Part is a piece of a verse.
type Part struct {
	Text        string // as shown, such as "Terah"
	Link        *Link  // nil if it is plain text
	Highlighted bool
}

// Highlighted reports whether the verse has a highlight.
func (v Verse) Highlighted() bool {
	return len(v.Highlights()) > 0
}

// Plain returns the text without the marks of its highlights.
func (v Verse) Plain() string {
	return strings.ReplaceAll(v.Text, highlightMark, "")
}

// Highlights returns the parts of the text between two marks.
func (v Verse) Highlights() []string {
	var highlights []string

	// Every second part is highlighted.
	parts := strings.Split(v.Text, highlightMark)
	for i := 1; i < len(parts); i += 2 {
		highlights = append(highlights, parts[i])
	}

	return highlights
}

// Parts returns the text in order, split at links and at the marks of its
// highlights.
func (v Verse) Parts() []Part {
	pieces := strings.Split(v.Text, highlightMark)
	parts := make([]Part, 0, len(pieces))

	// Every second piece is highlighted.
	for i, piece := range pieces {
		parts = append(parts, splitAtLinks(piece, i%2 == 1)...)
	}

	return parts
}

func splitAtLinks(text string, highlighted bool) []Part {
	var parts []Part

	rest := text

	for {
		before, after, opened := strings.Cut(rest, "[[")
		inside, next, closed := strings.Cut(after, "]]")

		if !opened || !closed {
			before = rest
		}

		if before != "" {
			parts = append(parts, Part{Text: before, Highlighted: highlighted})
		}

		if !opened || !closed {
			return parts
		}

		var link Link

		_ = link.UnmarshalText([]byte("[[" + inside + "]]")) // cannot fail with its brackets

		parts = append(parts, Part{Text: link.Text, Link: &link, Highlighted: highlighted})

		rest = next
	}
}

// CrossReference is a link such as "- Verse 1: [[acts-2#^v6|Acts 2:6]] (24)".
type CrossReference struct {
	Verse string
	Link  Link
	Score *int // nil if it has none
}
