package model

import "strings"

// highlightMark opens and closes a highlight, such as "==a city==".
const highlightMark = "=="

type Chapter struct {
	Aliases Aliases     `yaml:"aliases"`
	Text    ChapterText `validate:"-"   yaml:"-"`
}

type ChapterText struct {
	Source          string // as written
	Verses          []Verse
	CrossReferences []CrossReference
}

type Verse struct {
	Number int
	ID     string // such as "v1"
	Text   string
	Links  []Link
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

// Replace returns the text with each link written by link, and the text around
// the links by text.
func (v Verse) Replace(link func(Link) string, text func(string) string) string {
	var replaced strings.Builder

	rest := v.Text

	for {
		before, after, opened := strings.Cut(rest, "[[")
		inside, next, closed := strings.Cut(after, "]]")

		if !opened || !closed {
			replaced.WriteString(text(rest))

			return replaced.String()
		}

		var l Link

		_ = l.UnmarshalText([]byte("[[" + inside + "]]")) // cannot fail with its brackets

		replaced.WriteString(text(before) + link(l))

		rest = next
	}
}

// CrossReference is a link such as "- Verse 1: [[acts-2#^v6|Acts 2:6]] (24)".
type CrossReference struct {
	Verse int
	Link  Link
	Score *int // nil if it has none
}

type ChapterSchema struct {
	Head `yaml:",inline"`

	Properties ChapterProperties `yaml:"properties"`
}

type ChapterProperties struct {
	Aliases Property `validate:"required" yaml:"aliases"`
}
