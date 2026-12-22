package notes

import (
	"strings"

	"github.com/zerdaks/open-book/internal/model"
)

// Each function returns the note a link points to, or false if there is none yet.

func (n *Notes) Chapter(link string) (model.Chapter, bool) {
	note, ok := n.Chapters[linkName(link)]

	return note, ok
}

func (n *Notes) Person(link string) (model.Person, bool) {
	note, ok := n.People[linkName(link)]

	return note, ok
}

func (n *Notes) Place(link string) (model.Place, bool) {
	note, ok := n.Places[linkName(link)]

	return note, ok
}

func (n *Notes) Group(link string) (model.Group, bool) {
	note, ok := n.Groups[linkName(link)]

	return note, ok
}

func (n *Notes) Event(link string) (model.Event, bool) {
	note, ok := n.Events[linkName(link)]

	return note, ok
}

func (n *Notes) Period(link string) (model.Period, bool) {
	note, ok := n.Periods[linkName(link)]

	return note, ok
}

func (n *Notes) Border(link string) (model.Border, bool) {
	note, ok := n.Borders[linkName(link)]

	return note, ok
}

// exists reports whether a link has a note of any type.
func (n *Notes) exists(link string) bool {
	_, chapter := n.Chapter(link)
	_, person := n.Person(link)
	_, place := n.Place(link)
	_, group := n.Group(link)
	_, event := n.Event(link)
	_, period := n.Period(link)
	_, border := n.Border(link)

	return chapter || person || place || group || event || period || border
}

// linkName returns "genesis-12" for "[[genesis-12#^v1|Genesis 12:1]]".
func linkName(link string) string {
	return readProperty(link).Note
}

// readProperty reads a link in a property, such as "[[genesis-12#^v1|Genesis 12:1]]".
func readProperty(link string) model.Link {
	return readLink(strings.TrimSuffix(strings.TrimPrefix(link, "[["), "]]"))
}
