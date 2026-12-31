package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestNewGroup(t *testing.T) {
	all := &notes.Notes{
		Groups: map[string]model.Group{
			"hebrews": {
				Aliases:  model.Aliases{"Hebrews", "Hebrew"},
				PartOf:   model.Link{Note: "semites", Text: "Semites"},
				Wikidata: "Q1",
				Sources:  []string{"TIPNR"},
			},
			"levites":   {Aliases: model.Aliases{"Levites"}, PartOf: model.Link{Note: "hebrews"}, Sources: []string{"TIPNR"}},
			"chaldeans": {Aliases: model.Aliases{"Chaldeans"}, Sources: []string{"TIPNR"}},
		},
		People: map[string]model.Person{
			"abraham": {Aliases: model.Aliases{"Abraham"}, MemberOf: []model.Link{{Note: "hebrews"}}},
		},
		Events: map[string]model.Event{
			"exodus": {Aliases: model.Aliases{"Exodus"}, Participant: []model.Link{{Note: "hebrews"}}},
		},
		Periods: map[string]model.Period{
			"exile": {Aliases: model.Aliases{"Exile"}, Participant: []model.Link{{Note: "hebrews"}}},
		},
		Chapters: map[string]model.Chapter{
			"genesis-14": {Aliases: model.Aliases{"Genesis 14"}, Text: model.ChapterText{Verses: []model.Verse{
				{Number: "13", ID: "v13", Text: "Abram the [[hebrews|Hebrew]]"},
			}}},
		},
		Relations: relations.Relations{Notes: map[string]relations.Note{"hebrews": {
			Members:   []model.Link{{Note: "abraham"}},
			Subgroups: []model.Link{{Note: "levites"}},
			Events:    []model.Link{{Note: "exodus"}},
			Periods:   []model.Link{{Note: "exile"}},
			Mentions:  []model.Link{{Note: "genesis-14", Verse: "v13", Text: "Genesis 14:13"}},
		}}},
	}

	assert.Equal(t, Group{
		Name:       "Hebrews",
		OtherNames: []string{"Hebrew"},
		Members:    []Link{{Name: "Abraham", Href: "/people/abraham/"}},
		PartOf:     &Link{Name: "Semites"},
		Subgroups:  []Link{{Name: "Levites", Href: "/groups/levites/"}},
		Events:     []Link{{Name: "Exodus", Href: "/events/exodus/"}},
		Periods:    []Link{{Name: "Exile", Href: "/periods/exile/"}},
		Mentions:   []Mention{{Link{Name: "Genesis 14:13", Href: "/bible/genesis/14/#v13"}, []MentionPart{{Text: "Abram the "}, {"Hebrew", true}}}},
		Wikidata:   "Q1",
		Sources:    []string{"TIPNR"},
	}, NewGroup(all, "hebrews"))

	// Only what a note must have: the lists are empty, not nil.
	assert.Equal(t, Group{
		Name:       "Chaldeans",
		OtherNames: []string{},
		Members:    []Link{},
		Subgroups:  []Link{},
		Events:     []Link{},
		Periods:    []Link{},
		Mentions:   []Mention{},
		Sources:    []string{"TIPNR"},
	}, NewGroup(all, "chaldeans"))
}
