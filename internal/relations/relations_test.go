package relations

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/model"
)

func TestLoad(t *testing.T) {
	relations, err := Load([]byte(`{
		"terah": {"children": ["[[abraham]]", "[[sarah]]"]},
		"abraham": {"siblings": ["[[sarah]]"]},
		"ur-city": {"born_here": ["[[abraham]]"], "died_here": ["[[haran]]"]},
		"canaan-land": {"places": ["[[hebron]]"]},
		"hebrews": {"members": ["[[isaac]]"], "subgroups": ["[[levites]]"]}
	}`))
	require.NoError(t, err)
	assert.Equal(t, Relations{
		"terah":       {Children: []model.Link{{Note: "abraham"}, {Note: "sarah"}}},
		"abraham":     {Siblings: []model.Link{{Note: "sarah"}}},
		"ur-city":     {BornHere: []model.Link{{Note: "abraham"}}, DiedHere: []model.Link{{Note: "haran"}}},
		"canaan-land": {Places: []model.Link{{Note: "hebron"}}},
		"hebrews":     {Members: []model.Link{{Note: "isaac"}}, Subgroups: []model.Link{{Note: "levites"}}},
	}, relations)
}

func TestLoad_NotALink(t *testing.T) {
	_, err := Load([]byte(`{"terah": {"children": ["abraham"]}}`))
	require.ErrorContains(t, err, `not a link: "abraham"`)
}
