package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

func TestNewPerson(t *testing.T) {
	all := &notes.Notes{
		People: map[string]model.Person{
			"isaac": {
				Aliases:      model.Aliases{"Isaac", "Yitzhak"},
				Father:       model.Link{Note: "abraham"},
				Mother:       model.Link{Note: "sarah"},
				Spouse:       []model.Link{{Note: "rebekah"}},
				Sibling:      []model.Link{{Note: "ishmael"}},
				DateOfBirth:  -1896,
				DateOfDeath:  -1716,
				PlaceOfBirth: model.Link{Note: "gerar"},
				PlaceOfDeath: model.Link{Note: "hebron"},
				MemberOf:     []model.Link{{Note: "hebrews"}},
				Chronology:   "traditional",
				Certainty:    "probable",
				Sources:      []string{"TIPNR"},
			},
			"abraham": {Aliases: model.Aliases{"Abraham"}, Sources: []string{"TIPNR"}},
			"jacob":   {Aliases: model.Aliases{"Jacob"}, Father: model.Link{Note: "isaac"}, Sources: []string{"TIPNR"}},
			"judah":   {Aliases: model.Aliases{"Judah"}, Father: model.Link{Note: "jacob"}, Sources: []string{"TIPNR"}},
			"terah":   {Aliases: model.Aliases{"Terah"}, Sources: []string{"TIPNR"}},
		},
		Chapters: map[string]model.Chapter{
			"1-chronicles-1": {Aliases: model.Aliases{"1 Chronicles 1"}, Text: model.ChapterText{Verses: []model.Verse{
				{Number: 28, ID: "v28", Links: []model.Link{{Note: "isaac"}}},
			}}},
		},
		Places: map[string]model.Place{"hebron": {Aliases: model.Aliases{"Hebron"}}},
		Groups: map[string]model.Group{"hebrews": {Aliases: model.Aliases{"Hebrews"}}},
	}

	assert.Equal(t, Person{
		Name:         "Isaac",
		OtherNames:   []string{"Yitzhak"},
		Born:         "1896 BC",
		Died:         "1716 BC",
		Chronology:   "traditional",
		Father:       &Link{"Abraham", "/people/abraham/"},
		Mother:       &Link{Name: "Sarah"},
		Spouses:      []Link{{Name: "Rebekah"}},
		Siblings:     []Link{{Name: "Ishmael"}},
		Children:     []Link{{"Jacob", "/people/jacob/"}},
		PlaceOfBirth: &Link{Name: "Gerar"},
		PlaceOfDeath: &Link{"Hebron", "/places/hebron/"},
		MemberOf:     []Link{{"Hebrews", "/groups/hebrews/"}},
		Certainty:    "probable",
		FamilyTree: FamilyTree{
			Ancestors:   []Link{{"Abraham", "/people/abraham/"}},
			Descendants: []Descendant{{Link{"Jacob", "/people/jacob/"}, []Descendant{{Link{"Judah", "/people/judah/"}, []Descendant{}}}}},
		},
		Mentions: []Link{{"1 Chronicles 1:28", "/bible/1-chronicles/1/#v28"}},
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
		Mentions:   []Link{},
		Sources:    []string{"TIPNR"},
	}, NewPerson(all, "terah"))
}
