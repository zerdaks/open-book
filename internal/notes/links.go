package notes

import "github.com/zerdaks/open-book/internal/model"

// Each function returns the note a link points to, or false if there is none yet.

func (n *Notes) Chapter(link model.Link) (model.Chapter, bool) {
	note, ok := n.Chapters[link.Note]

	return note, ok
}

func (n *Notes) Person(link model.Link) (model.Person, bool) {
	note, ok := n.People[link.Note]

	return note, ok
}

func (n *Notes) Place(link model.Link) (model.Place, bool) {
	note, ok := n.Places[link.Note]

	return note, ok
}

func (n *Notes) Group(link model.Link) (model.Group, bool) {
	note, ok := n.Groups[link.Note]

	return note, ok
}

func (n *Notes) Event(link model.Link) (model.Event, bool) {
	note, ok := n.Events[link.Note]

	return note, ok
}

func (n *Notes) Period(link model.Link) (model.Period, bool) {
	note, ok := n.Periods[link.Note]

	return note, ok
}

func (n *Notes) Border(link model.Link) (model.Border, bool) {
	note, ok := n.Borders[link.Note]

	return note, ok
}

// exists reports whether a link has a note of any type.
func (n *Notes) exists(link model.Link) bool {
	_, chapter := n.Chapter(link)
	_, person := n.Person(link)
	_, place := n.Place(link)
	_, group := n.Group(link)
	_, event := n.Event(link)
	_, period := n.Period(link)
	_, border := n.Border(link)

	return chapter || person || place || group || event || period || border
}
