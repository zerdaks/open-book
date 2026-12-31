package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestNewPerson(t *testing.T) {
	all := &notes.Notes{
		People: map[string]model.Person{
			"isaac": {
				Aliases:      model.Aliases{"Isaac", "Yitzhak"},
				Father:       model.Link{Note: "abraham"},
				Mother:       model.Link{Note: "sarah", Text: "Sarah"},
				Spouse:       []model.Link{{Note: "rebekah", Text: "Rebekah"}},
				Sibling:      []model.Link{{Note: "ishmael", Text: "Ishmael"}},
				DateOfBirth:  -1896,
				DateOfDeath:  -1716,
				PlaceOfBirth: model.Link{Note: "gerar", Text: "Gerar"},
				PlaceOfDeath: model.Link{Note: "hebron"},
				MemberOf:     []model.Link{{Note: "hebrews"}},
				Uncertain:    []model.Link{{Note: "abraham"}, {Note: "ishmael", Text: "Ishmael"}},
				Chronology:   "traditional",
				Wikidata:     "Q1",
				Sources:      []string{"TIPNR"},
			},
			"abraham": {Aliases: model.Aliases{"Abraham"}, Sources: []string{"TIPNR"}},
			"jacob":   {Aliases: model.Aliases{"Jacob"}, Father: model.Link{Note: "isaac"}, Sources: []string{"TIPNR"}},
			"judah":   {Aliases: model.Aliases{"Judah"}, Father: model.Link{Note: "jacob"}, Sources: []string{"TIPNR"}},
			"terah":   {Aliases: model.Aliases{"Terah"}, Sources: []string{"TIPNR"}},
		},
		Chapters: map[string]model.Chapter{
			"1-chronicles-1": {Aliases: model.Aliases{"1 Chronicles 1"}, Text: model.ChapterText{Verses: []model.Verse{
				{Number: "28", ID: "v28", Text: "The sons of Abraham: [[isaac|Isaac]]"},
			}}},
		},
		Events: map[string]model.Event{
			"birth-of-isaac": {Aliases: model.Aliases{"Birth of Isaac"}, Participant: []model.Link{{Note: "isaac"}}, PointInTime: -1896},
		},
		Periods: map[string]model.Period{
			"lifetime-of-isaac": {Aliases: model.Aliases{"Lifetime of Isaac"}, Participant: []model.Link{{Note: "isaac"}}, StartTime: -1896},
		},
		Places: map[string]model.Place{"hebron": {Aliases: model.Aliases{"Hebron"}}},
		Groups: map[string]model.Group{"hebrews": {Aliases: model.Aliases{"Hebrews"}}},
		Relations: relations.Relations{Notes: map[string]relations.Note{
			"abraham": {Children: []model.Link{{Note: "isaac"}}},
			"sarah":   {Children: []model.Link{{Note: "isaac"}}},
			"isaac": {
				Children:  []model.Link{{Note: "jacob"}},
				Siblings:  []model.Link{{Note: "ishmael", Text: "Ishmael"}},
				Ancestors: []model.Link{{Note: "abraham"}},
				Events:    []model.Link{{Note: "birth-of-isaac"}},
				Periods:   []model.Link{{Note: "lifetime-of-isaac"}},
				Mentions:  []model.Link{{Note: "1-chronicles-1", Verse: "v28", Text: "1 Chronicles 1:28"}},
			},
			"jacob": {Children: []model.Link{{Note: "judah"}}},
		}},
	}

	assert.Equal(t, Person{
		Name:         "Isaac",
		OtherNames:   []string{"Yitzhak"},
		Born:         "1896 BC",
		Died:         "1716 BC",
		Chronology:   "traditional",
		Father:       &Link{Name: "Abraham", Href: "/people/abraham/", Uncertain: true},
		Mother:       &Link{Name: "Sarah"},
		Spouses:      []Link{{Name: "Rebekah"}},
		Siblings:     []Link{{Name: "Ishmael", Uncertain: true}},
		Children:     []Link{{Name: "Jacob", Href: "/people/jacob/"}},
		PlaceOfBirth: &Link{Name: "Gerar"},
		PlaceOfDeath: &Link{Name: "Hebron", Href: "/places/hebron/"},
		MemberOf:     []Link{{Name: "Hebrews", Href: "/groups/hebrews/"}},
		FamilyTree: FamilyTree{
			Ancestors:   []Link{{Name: "Abraham", Href: "/people/abraham/", Uncertain: true}},
			Descendants: []Descendant{{Link{Name: "Jacob", Href: "/people/jacob/"}, []Descendant{{Link{Name: "Judah", Href: "/people/judah/"}, []Descendant{}}}}},
		},
		Events:   []Link{{Name: "Birth of Isaac", Href: "/events/birth-of-isaac/"}},
		Periods:  []Link{{Name: "Lifetime of Isaac", Href: "/periods/lifetime-of-isaac/"}},
		Mentions: []Mention{{Link{Name: "1 Chronicles 1:28", Href: "/bible/1-chronicles/1/#v28"}, []MentionPart{{Text: "The sons of Abraham: "}, {"Isaac", true}}}},
		Wikidata: "Q1",
		Sources:  []string{"TIPNR"},
	}, NewPerson(all, "isaac"))

	// Only what a note must have: the lists are empty, not nil.
	assert.Equal(t, Person{
		Name:       "Terah",
		OtherNames: []string{},
		Spouses:    []Link{},
		Siblings:   []Link{},
		Children:   []Link{},
		MemberOf:   []Link{},
		FamilyTree: FamilyTree{Ancestors: []Link{}, Descendants: []Descendant{}},
		Events:     []Link{},
		Periods:    []Link{},
		Mentions:   []Mention{},
		Sources:    []string{"TIPNR"},
	}, NewPerson(all, "terah"))
}

func TestNewPerson_UncertainChild(t *testing.T) {
	naamah := model.Link{Note: "naamah"}
	all := &notes.Notes{People: map[string]model.Person{
		"naamah":   {Aliases: model.Aliases{"Naamah"}},
		"shem":     {Aliases: model.Aliases{"Shem"}, Mother: naamah, Uncertain: []model.Link{naamah}},
		"arphaxad": {Aliases: model.Aliases{"Arphaxad"}, Father: model.Link{Note: "shem"}},
	}, Relations: relations.Relations{Notes: map[string]relations.Note{
		"naamah": {Children: []model.Link{{Note: "shem"}}},
		"shem":   {Children: []model.Link{{Note: "arphaxad"}}},
	}}}

	shem := Link{Name: "Shem", Href: "/people/shem/", Uncertain: true}
	arphaxad := Link{Name: "Arphaxad", Href: "/people/arphaxad/"}

	person := NewPerson(all, "naamah")
	assert.Equal(t, []Link{shem}, person.Children)
	assert.Equal(t, []Descendant{{shem, []Descendant{{arphaxad, []Descendant{}}}}}, person.FamilyTree.Descendants)
}
