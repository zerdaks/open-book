package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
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
	}}

	assert.Equal(t, FamilyTree{
		Ancestors: []model.Link{link("nahor")},
		Descendants: []Descendant{
			{link("abraham"), []Descendant{{link("isaac"), []Descendant{{link("jacob"), none}}}}},
			{link("sarah"), []Descendant{{link("isaac"), nil}}}, // reached twice, so without jacob
		},
	}, all.FamilyTree("terah"))

	assert.Equal(t, FamilyTree{
		Ancestors:   []model.Link{link("nahor"), link("terah"), link("abraham"), link("isaac")},
		Descendants: none,
	}, all.FamilyTree("jacob"), "through isaac's father, not his mother")

	assert.Equal(t, FamilyTree{
		Ancestors:   []model.Link{link("daughter-of-lot"), link("moab")},
		Descendants: none,
	}, all.FamilyTree("ruth"), "through mothers, where there is no father")

	assert.Equal(t, FamilyTree{Descendants: none}, all.FamilyTree("lot"))
}
