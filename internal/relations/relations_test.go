package relations

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/model"
)

func TestLoad(t *testing.T) {
	relations, err := Load([]byte(`{"notes": {
		"terah": {"children": ["[[abraham]]", "[[sarah]]"], "ancestors": ["[[serug]]", "[[nahor]]"]},
		"abraham": {"siblings": ["[[sarah]]"], "events": ["[[birth-of-abraham]]"], "periods": ["[[lifetime-of-abraham]]"]},
		"ur-city": {"born_here": ["[[abraham]]"], "died_here": ["[[haran]]"]},
		"canaan-land": {"places": ["[[hebron]]"], "borders": ["[[canaan-genesis-10]]"]},
		"hebrews": {"members": ["[[isaac]]"], "subgroups": ["[[levites]]"], "mentions": ["[[genesis-14#^v13]]"]},
		"exodus": {"parts": ["[[plagues]]"], "followed_by": ["[[conquest]]"]}
	}, "events": ["[[birth-of-abraham]]", "[[exodus]]"], "periods": ["[[lifetime-of-abraham]]"], "verses": {
		"genesis-11": {"v26": {"events": ["[[birth-of-abraham]]"], "periods": ["[[lifetime-of-abraham]]"]}}
	}}`))
	require.NoError(t, err)
	assert.Equal(t, Relations{Notes: map[string]Note{
		"terah": {
			Children:  []model.Link{{Note: "abraham"}, {Note: "sarah"}},
			Ancestors: []model.Link{{Note: "serug"}, {Note: "nahor"}},
		},
		"abraham": {
			Siblings: []model.Link{{Note: "sarah"}},
			Events:   []model.Link{{Note: "birth-of-abraham"}},
			Periods:  []model.Link{{Note: "lifetime-of-abraham"}},
		},
		"ur-city":     {BornHere: []model.Link{{Note: "abraham"}}, DiedHere: []model.Link{{Note: "haran"}}},
		"canaan-land": {Places: []model.Link{{Note: "hebron"}}, Borders: []model.Link{{Note: "canaan-genesis-10"}}},
		"hebrews": {
			Members:   []model.Link{{Note: "isaac"}},
			Subgroups: []model.Link{{Note: "levites"}},
			Mentions:  []model.Link{{Note: "genesis-14", Verse: "v13"}},
		},
		"exodus": {Parts: []model.Link{{Note: "plagues"}}, FollowedBy: []model.Link{{Note: "conquest"}}},
	}, Events: []model.Link{{Note: "birth-of-abraham"}, {Note: "exodus"}}, Periods: []model.Link{{Note: "lifetime-of-abraham"}}, Verses: map[string]map[string]Verse{
		"genesis-11": {"v26": {Events: []model.Link{{Note: "birth-of-abraham"}}, Periods: []model.Link{{Note: "lifetime-of-abraham"}}}},
	}}, relations)
}

func TestLoad_NotALink(t *testing.T) {
	_, err := Load([]byte(`{"notes": {"terah": {"children": ["abraham"]}}}`))
	require.ErrorContains(t, err, `not a link: "abraham"`)
}
