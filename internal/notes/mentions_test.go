package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestMentions(t *testing.T) {
	levi, judah := model.Link{Note: "levi"}, model.Link{Note: "judah"}
	all := &Notes{Chapters: map[string]model.Chapter{
		"exodus-2": {Aliases: model.Aliases{"Exodus 2"}, Text: model.ChapterText{Verses: []model.Verse{
			{Number: 1, ID: "v1", Links: []model.Link{levi}},
		}}},
		"genesis-34": {Aliases: model.Aliases{"Genesis 34"}, Text: model.ChapterText{Verses: []model.Verse{
			{Number: 25, ID: "v25", Links: []model.Link{levi, judah, levi}},
			{Number: 26, ID: "v26", Links: []model.Link{judah}},
			{Number: 30, ID: "v30", Links: []model.Link{levi}},
		}}},
		"genesis-4": {Aliases: model.Aliases{"Genesis 4"}, Text: model.ChapterText{Verses: []model.Verse{
			{Number: 1, ID: "v1", Links: []model.Link{levi}},
		}}},
	}}

	assert.Equal(t, []model.Link{
		{Note: "genesis-4", Verse: "v1", Text: "Genesis 4:1"},
		{Note: "genesis-34", Verse: "v25", Text: "Genesis 34:25"},
		{Note: "genesis-34", Verse: "v30", Text: "Genesis 34:30"},
		{Note: "exodus-2", Verse: "v1", Text: "Exodus 2:1"},
	}, all.Mentions("levi"))
	assert.Empty(t, all.Mentions("dan"))
}
