package write

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/write/mappings"
)

func TestNewNotes(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	chapterBrief := brief.Brief{Verses: []brief.Verse{{Number: "1", Text: "Now the whole world had one language"}}}

	made, err := NewNotes(chapterBrief, &decisions.Decisions{}, mappings.Mappings{}, nil, chapter)
	require.NoError(t, err)

	assert.Empty(t, made.People)
	assert.Empty(t, made.Places)
	assert.Empty(t, made.Groups)
	assert.Empty(t, made.Events)
	assert.Empty(t, made.Periods)
	assert.Equal(t, map[string]model.Chapter{"genesis-11": {Text: model.ChapterText{Verses: []model.Verse{
		{Number: "1", ID: "v1", Text: "Now the whole world had one language"},
	}}}}, made.Chapters)
}
