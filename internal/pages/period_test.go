package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestNewPeriod(t *testing.T) {
	sojourn := model.Link{Note: "sojourn"}
	all := &notes.Notes{
		Periods: map[string]model.Period{
			"sojourn": {
				Aliases:     model.Aliases{"Sojourn", "Sojourn in Egypt"},
				StartTime:   -1921,
				EndTime:     -1491,
				Chronology:  "traditional",
				Participant: []model.Link{{Note: "abraham"}, {Note: "hebrews"}, {Note: "pharaoh", Text: "Pharaoh"}},
				Follows:     model.Link{Note: "lifetime-of-terah"},
				Wikidata:    "Q1",
				Sources:     []string{"TIPNR"},
			},
			"lifetime-of-terah": {Aliases: model.Aliases{"Lifetime of Terah"}, StartTime: -2126, EndTime: -1921},
			"wilderness":        {Aliases: model.Aliases{"Wilderness"}, StartTime: -1491, EndTime: -1451, Follows: sojourn},
		},
		Events: map[string]model.Event{
			"abraham-enters-canaan": {Aliases: model.Aliases{"Abraham enters Canaan"}, TimePeriod: sojourn},
		},
		People: map[string]model.Person{"abraham": {Aliases: model.Aliases{"Abraham"}}},
		Groups: map[string]model.Group{"hebrews": {Aliases: model.Aliases{"Hebrews"}}},
		Relations: relations.Relations{
			Notes: map[string]relations.Note{"sojourn": {
				FollowedBy: []model.Link{{Note: "wilderness"}},
				Events:     []model.Link{{Note: "abraham-enters-canaan"}},
			}},
			Periods: []model.Link{{Note: "lifetime-of-terah"}, {Note: "sojourn"}, {Note: "wilderness"}},
		},
	}

	assert.Equal(t, Period{
		Name:         "Sojourn",
		OtherNames:   []string{"Sojourn in Egypt"},
		When:         "1921 BC to 1491 BC",
		Chronology:   "traditional",
		DatedBy:      "traditional",
		Participants: []Link{{Name: "Abraham", Href: "/people/abraham/"}, {Name: "Hebrews", Href: "/groups/hebrews/"}, {Name: "Pharaoh"}},
		Follows:      &Link{Name: "Lifetime of Terah", Href: "/periods/lifetime-of-terah/"},
		FollowedBy:   []Link{{Name: "Wilderness", Href: "/periods/wilderness/"}},
		Events:       []Link{{Name: "Abraham enters Canaan", Href: "/events/abraham-enters-canaan/"}},
		Before:       []DatedEntry{{"Lifetime of Terah", "/periods/lifetime-of-terah/", "2126 BC to 1921 BC"}},
		After:        []DatedEntry{{"Wilderness", "/periods/wilderness/", "1491 BC to 1451 BC"}},
		Wikidata:     "Q1",
		Sources:      []string{"TIPNR"},
	}, NewPeriod(all, "sojourn"))

	// Only what a note must have: the lists are empty, not nil.
	exile := model.Period{Aliases: model.Aliases{"Exile"}, Sources: []string{"TIPNR"}}
	assert.Equal(t, Period{
		Name:         "Exile",
		OtherNames:   []string{},
		Participants: []Link{},
		FollowedBy:   []Link{},
		Events:       []Link{},
		Before:       []DatedEntry{},
		After:        []DatedEntry{},
		Sources:      []string{"TIPNR"},
	}, NewPeriod(&notes.Notes{Periods: map[string]model.Period{"exile": exile}}, "exile"))
}
