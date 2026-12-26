package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestMentions(t *testing.T) {
	levi, judah := model.Link{Note: "levi"}, model.Link{Note: "judah"}
	genesis4 := model.Verse{Number: "1", ID: "v1", Links: []model.Link{levi}}
	genesis34 := []model.Verse{
		{Number: "25", ID: "v25", Links: []model.Link{levi, judah, levi}},
		{Number: "26", ID: "v26", Links: []model.Link{judah}},
		{Number: "30", ID: "v30", Links: []model.Link{levi}},
	}
	exodus2 := model.Verse{Number: "1", ID: "v1", Text: "a daughter of [[levi|Levi]]", Links: []model.Link{levi}}
	all := &Notes{Chapters: map[string]model.Chapter{
		"exodus-2":   {Aliases: model.Aliases{"Exodus 2"}, Text: model.ChapterText{Verses: []model.Verse{exodus2}}},
		"genesis-34": {Aliases: model.Aliases{"Genesis 34"}, Text: model.ChapterText{Verses: genesis34}},
		"genesis-4":  {Aliases: model.Aliases{"Genesis 4"}, Text: model.ChapterText{Verses: []model.Verse{genesis4}}},
	}}

	assert.Equal(t, []Mention{
		{model.Link{Note: "genesis-4", Verse: "v1", Text: "Genesis 4:1"}, genesis4},
		{model.Link{Note: "genesis-34", Verse: "v25", Text: "Genesis 34:25"}, genesis34[0]},
		{model.Link{Note: "genesis-34", Verse: "v30", Text: "Genesis 34:30"}, genesis34[2]},
		{model.Link{Note: "exodus-2", Verse: "v1", Text: "Exodus 2:1"}, exodus2},
	}, all.Mentions("levi"))
	assert.Empty(t, all.Mentions("dan"))
}
