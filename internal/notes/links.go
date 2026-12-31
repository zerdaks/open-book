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

func (n *Notes) Claim(link model.Link) (model.Claim, bool) {
	note, ok := n.Claims[link.Note]

	return note, ok
}

func (n *Notes) Period(link model.Link) (model.Period, bool) {
	note, ok := n.Periods[link.Note]

	return note, ok
}
