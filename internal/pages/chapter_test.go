package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestNewChapter(t *testing.T) {
	all := &notes.Notes{
		People: map[string]model.Person{"abraham": {Aliases: model.Aliases{"Abraham"}}},
		Places: map[string]model.Place{"ur-city": {Aliases: model.Aliases{"Ur (city)"}}},
		Events: map[string]model.Event{"birth-of-lot": {Aliases: model.Aliases{"Birth of Lot"}, Verses: []model.Link{
			{Note: "genesis-9", Verse: "v2", Text: "Genesis 9:2"},
		}}},
		Chapters: map[string]model.Chapter{
			"genesis-1":     {Aliases: model.Aliases{"Genesis 1"}},
			"genesis-10":    {Aliases: model.Aliases{"Genesis 10"}},
			"exodus-1":      {Aliases: model.Aliases{"Exodus 1"}},
			"revelation-22": {Aliases: model.Aliases{"Revelation 22"}},
			"genesis-9": {Aliases: model.Aliases{"Genesis 9"}, Text: model.ChapterText{Verses: []model.Verse{
				{Number: "1", Text: "Then ==[[abraham|Abram]] left== [[ur-city|Ur]]"},
				{Number: "2", ID: "v2"},
				{Number: "3", Text: "with [[lot|Lot]]."},
			}}},
		},
		Relations: relations.Relations{Verses: map[string]map[string]relations.Verse{
			"genesis-9": {"v2": {Events: []model.Link{{Note: "birth-of-lot"}}}},
		}},
	}

	// Lot and Genesis 8 have no note.
	assert.Equal(t, ChapterPage{
		Name:        "Genesis 9",
		Description: "Genesis 9: Then Abram left Ur with Lot.",
		Previous:    &Link{Name: "Genesis 8"},
		Next:        &Link{Name: "Genesis 10", Href: "/bible/genesis/10/"},
		Verses: []VerseText{
			{Number: "1", Text: []VersePart{
				{Text: "Then "},
				{Text: "Abram", Href: "/people/abraham/", Highlighted: true},
				{Text: " left", Highlighted: true},
				{Text: " "},
				{Text: "Ur", Href: "/places/ur-city/"},
			}},
			{Number: "2", Text: []VersePart{}, Margin: Margin{
				Events: []Link{{Name: "Birth of Lot", Href: "/events/birth-of-lot/"}},
			}},
			{Number: "3", Text: []VersePart{{Text: "with "}, {Text: "Lot"}, {Text: "."}}},
		},
	}, NewChapter(all, "genesis-9"))

	exodus := NewChapter(all, "exodus-1")
	assert.Equal(t, &Link{Name: "Genesis 50"}, exodus.Previous)
	assert.Equal(t, &Link{Name: "Exodus 2"}, exodus.Next)

	assert.Nil(t, NewChapter(all, "genesis-1").Previous)
	assert.Nil(t, NewChapter(all, "revelation-22").Next)
}

func TestShorten(t *testing.T) {
	assert.Equal(t, "one two", shorten("one two", 7))
	assert.Equal(t, "one two…", shorten("one two, three", 10))
	assert.Equal(t, "“one…", shorten("“one two", 5))
}
