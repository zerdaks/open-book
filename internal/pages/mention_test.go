package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestNewMentions(t *testing.T) {
	all := &notes.Notes{Chapters: map[string]model.Chapter{
		"genesis-11": {Aliases: model.Aliases{"Genesis 11"}, Text: model.ChapterText{Verses: []model.Verse{{
			Number: "29", ID: "v29",
			Text:  "[[abraham|Abram]] and [[nahor|Nahor]] took wives. ==The wife of [[abraham|Abram]]== was Sarai",
			Links: []model.Link{{Note: "abraham"}, {Note: "nahor"}, {Note: "abraham"}},
		}}}},
	}, Relations: relations.Relations{Notes: map[string]relations.Note{"abraham": {Mentions: []model.Link{
		{Note: "genesis-11", Verse: "v29"},
		{Note: "genesis-11", Verse: "v99"}, // not in the chapter
		{Note: "genesis-12", Verse: "v1"},  // no such chapter
	}}}}}

	// Both of his names are marked, and nobody else's.
	assert.Equal(t, []Mention{{
		Verse: Link{Name: "Genesis 11:29", Href: "/bible/genesis/11/#v29"},
		Text: []MentionPart{
			{"Abram", true}, {Text: " and "}, {Text: "Nahor"}, {Text: " took wives. The wife of "}, {"Abram", true}, {Text: " was Sarai"},
		},
	}}, newMentions(all, "abraham"))
}
