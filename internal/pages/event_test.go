package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestNewEvent(t *testing.T) {
	verses := []model.Link{
		{Note: "genesis-11", Verse: "v31", Text: "Genesis 11:31–32"},
		{Note: "genesis-12", Verse: "v1", Text: "Genesis 12:1–9"},
	}
	all := &notes.Notes{
		Events: map[string]model.Event{
			"abraham-enters-canaan": {
				Aliases:     model.Aliases{"Abraham enters Canaan", "Call of Abraham"},
				PointInTime: -1921,
				Chronology:  "traditional",
				Participant: []model.Link{{Note: "abraham"}, {Note: "hebrews"}, {Note: "pharaoh", Text: "Pharaoh"}},
				Location:    []model.Link{{Note: "canaan-land"}, {Note: "negev", Text: "Negev"}},
				TimePeriod:  model.Link{Note: "sojourn"},
				PartOf:      model.Link{Note: "life-of-abraham", Text: "Life of Abraham"},
				Follows:     model.Link{Note: "birth-of-abraham"},
				Verses:      verses,
				Wikidata:    "Q1",
				Sources:     []string{"TIPNR"},
			},
			"birth-of-abraham": {Aliases: model.Aliases{"Birth of Abraham"}, PointInTime: -1996, Verses: verses},
			"altar-at-shechem": {
				Aliases: model.Aliases{"Altar at Shechem"}, PointInTime: -1920, Verses: verses,
				PartOf: model.Link{Note: "abraham-enters-canaan"},
			},
			"battle-of-siddim": {
				Aliases: model.Aliases{"Battle of Siddim"}, PointInTime: -1913, Verses: verses,
				Follows: model.Link{Note: "abraham-enters-canaan"},
			},
		},
		Periods:  map[string]model.Period{"sojourn": {Aliases: model.Aliases{"Sojourn"}}},
		People:   map[string]model.Person{"abraham": {Aliases: model.Aliases{"Abraham"}}},
		Groups:   map[string]model.Group{"hebrews": {Aliases: model.Aliases{"Hebrews"}}},
		Places:   map[string]model.Place{"canaan-land": {Aliases: model.Aliases{"Canaan (land)"}}},
		Chapters: map[string]model.Chapter{"genesis-11": {}},
		Relations: relations.Relations{
			Notes: map[string]relations.Note{"abraham-enters-canaan": {
				Parts:      []model.Link{{Note: "altar-at-shechem"}},
				FollowedBy: []model.Link{{Note: "battle-of-siddim"}},
			}},
			Events: []model.Link{{Note: "birth-of-abraham"}, {Note: "abraham-enters-canaan"}, {Note: "altar-at-shechem"}, {Note: "battle-of-siddim"}},
		},
	}

	assert.Equal(t, Event{
		Name:         "Abraham enters Canaan",
		OtherNames:   []string{"Call of Abraham"},
		When:         "1921 BC",
		Chronology:   "traditional",
		DatedBy:      "traditional",
		Participants: []Link{{Name: "Abraham", Href: "/people/abraham/"}, {Name: "Hebrews", Href: "/groups/hebrews/"}, {Name: "Pharaoh"}},
		Locations:    []Link{{Name: "Canaan (land)", Href: "/places/canaan-land/"}, {Name: "Negev"}},
		Period:       &Link{Name: "Sojourn", Href: "/periods/sojourn/"},
		PartOf:       &Link{Name: "Life of Abraham"},
		Parts:        []Link{{Name: "Altar at Shechem", Href: "/events/altar-at-shechem/"}},
		Follows:      &Link{Name: "Birth of Abraham", Href: "/events/birth-of-abraham/"},
		FollowedBy:   []Link{{Name: "Battle of Siddim", Href: "/events/battle-of-siddim/"}},
		Verses:       []Link{{Name: "Genesis 11:31–32", Href: "/bible/genesis/11/#v31"}, {Name: "Genesis 12:1–9"}},
		Before:       []DatedEntry{{"Birth of Abraham", "/events/birth-of-abraham/", "1996 BC"}},
		After: []DatedEntry{
			{"Altar at Shechem", "/events/altar-at-shechem/", "1920 BC"},
			{"Battle of Siddim", "/events/battle-of-siddim/", "1913 BC"},
		},
		Wikidata: "Q1",
		Sources:  []string{"TIPNR"},
	}, NewEvent(all, "abraham-enters-canaan"))

	// Only what a note must have: the lists are empty, not nil.
	flood := model.Event{Aliases: model.Aliases{"Flood"}, Verses: verses[:1], Sources: []string{"TIPNR"}}
	assert.Equal(t, Event{
		Name:         "Flood",
		OtherNames:   []string{},
		Participants: []Link{},
		Locations:    []Link{},
		Parts:        []Link{},
		FollowedBy:   []Link{},
		Verses:       []Link{{Name: "Genesis 11:31–32"}},
		Before:       []DatedEntry{},
		After:        []DatedEntry{},
		Sources:      []string{"TIPNR"},
	}, NewEvent(&notes.Notes{Events: map[string]model.Event{"flood": flood}}, "flood"))
}

func TestAround(t *testing.T) {
	order := []model.Link{{Note: "a"}, {Note: "b"}, {Note: "c"}, {Note: "d"}, {Note: "e"}, {Note: "f"}, {Note: "g"}, {Note: "h"}, {Note: "i"}}

	before, after := around(order, "a")
	assert.Empty(t, before, "the first has none before it")
	assert.Equal(t, order[1:4], after)

	before, after = around(order, "e")
	assert.Equal(t, order[1:4], before)
	assert.Equal(t, order[5:8], after)

	before, after = around(order, "i")
	assert.Equal(t, order[5:8], before)
	assert.Empty(t, after, "the last has none after it")

	before, after = around(order, "z")
	assert.Empty(t, before, "not in the order")
	assert.Empty(t, after, "not in the order")
}
