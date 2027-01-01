package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestNewPlace(t *testing.T) {
	canaan := model.Link{Note: "canaan-land"}
	all := &notes.Notes{
		Places: map[string]model.Place{
			"canaan-land": {
				Aliases:              model.Aliases{"Canaan (land)", "Canaan", "Promised Land"},
				LocatedIn:            model.Link{Note: "levant", Text: "Levant"},
				SaidToBeTheSameAs:    []model.Link{{Note: "phoenicia", Text: "Phoenicia"}},
				PlaceType:            []string{"region", "settlement"},
				CoordinateLocation:   []float64{32.766667, 35.333333},
				CoordinateConfidence: 1000,
				Wikidata:             "Q1",
				Sources:              []string{"TIPNR"},
			},
			"hebron": {Aliases: model.Aliases{"Hebron"}, LocatedIn: canaan, Sources: []string{"TIPNR"}},
		},
		People: map[string]model.Person{
			"isaac": {Aliases: model.Aliases{"Isaac"}, PlaceOfBirth: canaan},
			"sarah": {Aliases: model.Aliases{"Sarah"}, PlaceOfDeath: canaan},
		},
		Events: map[string]model.Event{
			"abraham-enters-canaan": {Aliases: model.Aliases{"Abraham enters Canaan"}, Location: []model.Link{canaan}},
		},
		Borders: map[string]model.Border{
			"canaan-border": {BorderOf: canaan, Verses: []model.Link{
				{Note: "genesis-10", Verse: "v19", Text: "Genesis 10:19–20"},
				{Note: "genesis-15", Verse: "v18", Text: "Genesis 15:18"},
			}},
			"numbers-border": {BorderOf: canaan, Verses: []model.Link{{Note: "numbers-34", Verse: "v2", Text: "Numbers 34:2"}}},
		},
		Chapters: map[string]model.Chapter{
			"genesis-10": {},
			"genesis-11": {Aliases: model.Aliases{"Genesis 11"}, Text: model.ChapterText{Verses: []model.Verse{
				{Number: "31", ID: "v31", Text: "to go to [[canaan-land|Canaan]]"},
			}}},
		},
		Relations: relations.Relations{Notes: map[string]relations.Note{"canaan-land": {
			Places:   []model.Link{{Note: "hebron"}},
			BornHere: []model.Link{{Note: "isaac"}},
			DiedHere: []model.Link{{Note: "sarah"}},
			Borders:  []model.Link{{Note: "canaan-border"}, {Note: "numbers-border"}},
			Events:   []model.Link{{Note: "abraham-enters-canaan"}},
			Mentions: []model.Link{{Note: "genesis-11", Verse: "v31", Text: "Genesis 11:31"}},
		}}},
	}

	assert.Equal(t, Place{
		Name:                 "Canaan (land)",
		OtherNames:           []string{"Promised Land"},
		Types:                []string{"region", "settlement"},
		LocatedIn:            &Link{Name: "Levant"},
		PlacesIn:             []Link{{Name: "Hebron", Href: "/places/hebron/"}},
		SaidToBeTheSameAs:    []Link{{Name: "Phoenicia"}},
		BornHere:             []Link{{Name: "Isaac", Href: "/people/isaac/"}},
		DiedHere:             []Link{{Name: "Sarah", Href: "/people/sarah/"}},
		Borders:              []Link{{Name: "Genesis 10:19–20", Href: "/bible/genesis/10/#v19"}, {Name: "Genesis 15:18"}, {Name: "Numbers 34:2"}},
		Coordinates:          []float64{32.766667, 35.333333},
		CoordinateConfidence: 1000,
		Events:               []Link{{Name: "Abraham enters Canaan", Href: "/events/abraham-enters-canaan/"}},
		Mentions:             []Mention{{Link{Name: "Genesis 11:31", Href: "/bible/genesis/11/#v31"}, []MentionPart{{Text: "to go to "}, {"Canaan", true}}}},
		Wikidata:             "Q1",
		Sources:              []string{"TIPNR"},
	}, NewPlace(all, "canaan-land"))

	// Only what a note must have: the lists are empty, not nil.
	all.Places["hebron"] = model.Place{Aliases: model.Aliases{"Hebron"}, Sources: []string{"TIPNR"}}
	assert.Equal(t, Place{
		Name:              "Hebron",
		OtherNames:        []string{},
		Types:             []string{},
		PlacesIn:          []Link{},
		SaidToBeTheSameAs: []Link{},
		BornHere:          []Link{},
		DiedHere:          []Link{},
		Borders:           []Link{},
		Events:            []Link{},
		Mentions:          []Mention{},
		Sources:           []string{"TIPNR"},
	}, NewPlace(all, "hebron"))
}
