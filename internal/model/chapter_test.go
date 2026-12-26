package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChapter(t *testing.T) {
	chapter, err := LoadNote[Chapter](readSchemas(t).Chapter, readTestdata(t, "chapter.md"))
	require.NoError(t, err)
	assert.Equal(t, []Verse{{
		Number: "1", ID: "v1", Text: "The LORD had said to [[abraham|Abram]], “Leave your country.”",
		Links: []Link{{Note: "abraham", Text: "Abram"}},
	}}, chapter.Text.Verses)
}

func TestChapterText_RelatedTo(t *testing.T) {
	first := CrossReference{Verse: "1", Link: Link{Note: "acts-2", Verse: "v6"}}
	second := CrossReference{Verse: "1", Link: Link{Note: "acts-7", Verse: "v3"}}
	text := ChapterText{CrossReferences: []CrossReference{first, {Verse: "11"}, second}}

	assert.Equal(t, []CrossReference{first, second}, text.RelatedTo(Verse{Number: "1"}))
	assert.Empty(t, text.RelatedTo(Verse{Number: "2"}))
}
