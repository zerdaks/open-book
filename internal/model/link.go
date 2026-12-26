package model

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

var errLink = errors.New("not a link")

// Link is a link such as [[genesis-12#^v1|Genesis 12:1]].
type Link struct {
	Note  string // "genesis-12"
	Verse string // "v1"
	Text  string // "Genesis 12:1"
	Embed bool   // written ![[...]]
}

// Verses returns the first and last verse the link covers, such as 1 and 9 for
// "Genesis 11:1–9", or 0 and 0 if it is not to a verse.
func (l Link) Verses() (int, int) {
	first, err := strconv.Atoi(strings.TrimPrefix(l.Verse, "v"))
	if err != nil {
		return 0, 0
	}

	// Only the text shown has the last verse.
	verses := l.Text[strings.LastIndex(l.Text, ":")+1:]
	_, end, _ := strings.Cut(verses, "–")

	last, err := strconv.Atoi(end)
	if err != nil {
		return first, first
	}

	return first, last
}

// UnmarshalText reads a link as it is written in a note.
func (l *Link) UnmarshalText(text []byte) error {
	link, embed := strings.CutPrefix(string(text), "!")

	link, opened := strings.CutPrefix(link, "[[")
	link, closed := strings.CutSuffix(link, "]]")

	if !opened || !closed {
		return fmt.Errorf("%w: %q", errLink, text)
	}

	target, shown, _ := strings.Cut(link, "|")
	note, verse, _ := strings.Cut(target, "#^")

	*l = Link{Note: note, Verse: verse, Text: shown, Embed: embed}

	return nil
}

// MarshalText writes a link as UnmarshalText reads it, or nothing if it is empty.
func (l Link) MarshalText() ([]byte, error) {
	if l == (Link{}) {
		return nil, nil
	}

	link := l.Note
	if l.Verse != "" {
		link += "#^" + l.Verse
	}

	if l.Text != "" {
		link += "|" + l.Text
	}

	link = "[[" + link + "]]"
	if l.Embed {
		link = "!" + link
	}

	return []byte(link), nil
}

// MarshalYAML writes a link in double quotes, as notes do.
func (l Link) MarshalYAML() (any, error) {
	text, err := l.MarshalText()
	if err != nil {
		return nil, err
	}

	return &yaml.Node{Kind: yaml.ScalarNode, Style: yaml.DoubleQuotedStyle, Value: string(text)}, nil
}
