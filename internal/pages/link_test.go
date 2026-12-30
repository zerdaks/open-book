package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

func TestLinkTo(t *testing.T) {
	all := &notes.Notes{
		People:  map[string]model.Person{"terah-son-of-nahor": {Aliases: model.Aliases{"Terah (son of Nahor)"}}},
		Places:  map[string]model.Place{"ur-city": {Aliases: model.Aliases{"Ur (city)"}}},
		Groups:  map[string]model.Group{"hebrews": {Aliases: model.Aliases{"Hebrews"}}},
		Events:  map[string]model.Event{"flood": {Aliases: model.Aliases{"Flood"}}},
		Periods: map[string]model.Period{"exile": {Aliases: model.Aliases{"Exile"}}},
	}

	assert.Equal(t, Link{Name: "Terah (son of Nahor)", Href: "/people/terah-son-of-nahor/"},
		linkToPerson(all, model.Link{Note: "terah-son-of-nahor"}))
	assert.Equal(t, Link{Name: "Ur (city)", Href: "/places/ur-city/"}, linkToPlace(all, model.Link{Note: "ur-city"}))
	assert.Equal(t, Link{Name: "Hebrews", Href: "/groups/hebrews/"}, linkToGroup(all, model.Link{Note: "hebrews"}))
	assert.Equal(t, Link{Name: "Flood", Href: "/events/flood/"}, linkToEvent(all, model.Link{Note: "flood"}))
	assert.Equal(t, Link{Name: "Exile", Href: "/periods/exile/"}, linkToPeriod(all, model.Link{Note: "exile"}))

	// Without a note.
	assert.Equal(t, Link{Name: "Hagar"}, linkToPerson(all, model.Link{Note: "hagar", Text: "Hagar"}))
	assert.Equal(t, Link{Name: "Benjamin (land)"}, linkToPlace(all, model.Link{Note: "benjamin-land", Text: "Benjamin (land)"}))
	assert.Equal(t, Link{Name: "Amorites"}, linkToGroup(all, model.Link{Note: "amorites", Text: "Amorites"}))
	assert.Equal(t, Link{Name: "Birth of Shem"}, linkToEvent(all, model.Link{Note: "birth-of-shem", Text: "Birth of Shem"}))
	assert.Equal(t, Link{Name: "Patriarchal Age"}, linkToPeriod(all, model.Link{Note: "patriarchal-age", Text: "Patriarchal Age"}))
}

func TestLinkToParticipant(t *testing.T) {
	all := &notes.Notes{
		People: map[string]model.Person{"abraham": {Aliases: model.Aliases{"Abraham"}}},
		Groups: map[string]model.Group{"hebrews": {Aliases: model.Aliases{"Hebrews"}}},
	}

	assert.Equal(t, Link{Name: "Abraham", Href: "/people/abraham/"}, linkToParticipant(all, model.Link{Note: "abraham"}))
	assert.Equal(t, Link{Name: "Hebrews", Href: "/groups/hebrews/"}, linkToParticipant(all, model.Link{Note: "hebrews"}))
	assert.Equal(t, Link{Name: "Pharaoh"}, linkToParticipant(all, model.Link{Note: "pharaoh", Text: "Pharaoh"}))
}

func TestLinkToVerse(t *testing.T) {
	all := &notes.Notes{Chapters: map[string]model.Chapter{"genesis-11": {}}}

	assert.Equal(t, Link{Name: "Genesis 11:31–32", Href: "/bible/genesis/11/#v31"},
		linkToVerse(all, model.Link{Note: "genesis-11", Verse: "v31", Text: "Genesis 11:31–32"}))
	assert.Equal(t, Link{Name: "Genesis 12:1–9"},
		linkToVerse(all, model.Link{Note: "genesis-12", Verse: "v1", Text: "Genesis 12:1–9"}))
}
