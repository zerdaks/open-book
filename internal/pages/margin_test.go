package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestNewMargin(t *testing.T) {
	score, zero := 24, 0
	sojourn := model.Link{Note: "sojourn"}
	all := &notes.Notes{
		Chapters: map[string]model.Chapter{
			"acts-2": {},
			"genesis-12": {Text: model.ChapterText{CrossReferences: []model.CrossReference{
				{Verse: "1", Link: model.Link{Note: "acts-7", Verse: "v3", Text: "Acts 7:3"}, Score: &score},
				{Verse: "1", Link: model.Link{Note: "acts-2", Verse: "v6", Text: "Acts 2:6–8"}, Score: &zero},
				{Verse: "1", Link: model.Link{Note: "acts-2", Verse: "v1", Text: "Acts 2:1"}},
			}}},
		},
		Events: map[string]model.Event{
			"call": {Aliases: model.Aliases{"Call"}, PointInTime: -1922, TimePeriod: sojourn, Verses: []model.Link{
				{Note: "genesis-12", Verse: "v1", Text: "Genesis 12:1"},
			}},
			"journey": {Aliases: model.Aliases{"Journey"}, PointInTime: -1921, TimePeriod: sojourn, Verses: []model.Link{
				{Note: "genesis-12", Verse: "v1", Text: "Genesis 12:1–9"},
			}},
		},
		Claims: map[string]model.Claim{
			"quoted": {Aliases: model.Aliases{"Quoted"}, MainSubject: []model.Link{
				{Note: "genesis-12", Verse: "v1", Text: "Genesis 12:1"},
			}},
			"about": {Aliases: model.Aliases{"About"}, MainSubject: []model.Link{
				{Note: "genesis-11", Verse: "v1", Text: "Genesis 11:1"},
				{Note: "genesis-12", Verse: "v1", Text: "Genesis 12:1–3"},
			}},
		},
		Periods: map[string]model.Period{"sojourn": {Aliases: model.Aliases{"Sojourn"}}},
		Relations: relations.Relations{Verses: map[string]map[string]relations.Verse{"genesis-12": {"v1": {
			Events:  []model.Link{{Note: "call"}, {Note: "journey"}},
			Periods: []model.Link{sojourn},
			Claims:  []model.Link{{Note: "about"}, {Note: "quoted"}},
		}}}},
	}

	assert.Equal(t, Margin{
		Periods: []Link{{Name: "Sojourn", Href: "/periods/sojourn/"}},
		Events:  []Link{{Name: "Call", Href: "/events/call/"}, {Name: "Journey (1–9)", Href: "/events/journey/"}},
		Claims:  []Link{{Name: "About (1–3)", Href: "/claims/about/"}, {Name: "Quoted", Href: "/claims/quoted/"}},
		Related: []RelatedVerse{
			{Link{Name: "Acts 7:3"}, &score}, // Acts 7 has no note
			{Link{Name: "Acts 2:6–8", Href: "/bible/acts/2/#v6"}, &zero},
			{Link{Name: "Acts 2:1", Href: "/bible/acts/2/#v1"}, nil},
		},
	}, newMargin(all, "genesis-12", model.Verse{Number: "1", ID: "v1"}))
	assert.Empty(t, newMargin(all, "genesis-12", model.Verse{Number: "2", ID: "v2"}))
}
