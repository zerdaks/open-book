package model

import (
	"errors"
	"fmt"
	"strings"
)

var errLink = errors.New("not a link")

// Link is a link such as [[genesis-12#^v1|Genesis 12:1]].
type Link struct {
	Note  string // "genesis-12"
	Verse string // "v1"
	Text  string // "Genesis 12:1"
	Embed bool   // written ![[...]]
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
