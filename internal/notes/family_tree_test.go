package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestFamilyTree(t *testing.T) {
	link := func(note string) model.Link { return model.Link{Note: note} }
	none := []Descendant{}
	all := &Notes{People: map[string]model.Person{
		"terah":   {Father: link("nahor")}, // nahor has no note yet
		"abraham": {Father: link("terah"), DateOfBirth: -1996},
		"sarah":   {Father: link("terah"), DateOfBirth: -1986},
		"isaac":   {Father: link("abraham"), Mother: link("sarah")},
		"jacob":   {Father: link("isaac")},
		"moab":    {Mother: link("daughter-of-lot")},
		"ruth":    {Mother: link("moab")},
		"lot":     {},
		"shelah":  {Father: link("cainan"), Mother: link("melka"), Uncertain: []model.Link{link("cainan")}},
		"eber":    {Father: link("shelah")},
	}, Relations: relations.Relations{Notes: map[string]relations.Note{
		"nahor":           {Children: []model.Link{link("terah")}},
		"terah":           {Children: []model.Link{link("abraham"), link("sarah")}, Ancestors: []model.Link{link("nahor")}},
		"abraham":         {Children: []model.Link{link("isaac")}},
		"sarah":           {Children: []model.Link{link("isaac")}},
		"isaac":           {Children: []model.Link{link("jacob")}},
		"jacob":           {Ancestors: []model.Link{link("nahor"), link("terah"), link("abraham"), link("isaac")}},
		"daughter-of-lot": {Children: []model.Link{link("moab")}},
		"moab":            {Children: []model.Link{link("ruth")}},
		"ruth":            {Ancestors: []model.Link{link("daughter-of-lot"), link("moab")}},
		"cainan":          {Children: []model.Link{link("shelah")}},
		"melka":           {Children: []model.Link{link("shelah")}},
		"shelah":          {Children: []model.Link{link("eber")}},
		"eber":            {Ancestors: []model.Link{link("cainan"), link("shelah")}},
	}}}

	assert.Equal(t, FamilyTree{
		Ancestors: []Ancestor{{Person: link("nahor")}},
		Descendants: []Descendant{
			{link("abraham"), []Descendant{{link("isaac"), []Descendant{{link("jacob"), none}}}}},
			{link("sarah"), []Descendant{{link("isaac"), nil}}}, // reached twice, so without jacob
		},
	}, all.FamilyTree("terah"))

	assert.Equal(t, FamilyTree{
		Ancestors:   []Ancestor{{Person: link("nahor")}, {Person: link("terah")}, {Person: link("abraham")}, {Person: link("isaac")}},
		Descendants: none,
	}, all.FamilyTree("jacob"), "through isaac's father, not his mother")

	assert.Equal(t, FamilyTree{
		Ancestors:   []Ancestor{{Person: link("daughter-of-lot")}, {Person: link("moab")}},
		Descendants: none,
	}, all.FamilyTree("ruth"), "through mothers, where there is no father")

	assert.Equal(t, FamilyTree{Descendants: none}, all.FamilyTree("lot"))

	assert.Equal(t, FamilyTree{
		Ancestors:   []Ancestor{{Person: link("cainan"), Uncertain: true}, {Person: link("shelah")}},
		Descendants: none,
	}, all.FamilyTree("eber"), "through shelah's father, who is uncertain")
}
