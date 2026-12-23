package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestMembers(t *testing.T) {
	hebrews, levites := model.Link{Note: "hebrews"}, model.Link{Note: "levites"}
	all := &Notes{
		People: map[string]model.Person{
			"aaron":   {MemberOf: []model.Link{hebrews}}, // no date of birth
			"isaac":   {MemberOf: []model.Link{hebrews}, DateOfBirth: -1896},
			"abraham": {MemberOf: []model.Link{{Note: "semites"}, hebrews}, DateOfBirth: -1996},
			"gershon": {MemberOf: []model.Link{levites}},
			"pharaoh": {},
		},
		Groups: map[string]model.Group{"hebrews": {}, "levites": {PartOf: hebrews}},
	}

	assert.Equal(t, []model.Link{{Note: "abraham"}, {Note: "isaac"}, {Note: "aaron"}}, all.Members("hebrews"),
		"without gershon, a member of a subgroup")
	assert.Empty(t, all.Members("chaldeans"))
}

func TestSubgroups(t *testing.T) {
	hebrews, levites := model.Link{Note: "hebrews"}, model.Link{Note: "levites"}
	all := &Notes{Groups: map[string]model.Group{
		"hebrews":    {},
		"levites":    {PartOf: hebrews},
		"benjamites": {PartOf: hebrews},
		"kohathites": {PartOf: levites},
	}}

	assert.Equal(t, []model.Link{{Note: "benjamites"}, {Note: "levites"}}, all.Subgroups("hebrews"),
		"without kohathites, part of a subgroup")
	assert.Empty(t, all.Subgroups("benjamites"))
}
