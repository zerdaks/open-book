package write

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/write/mappings"
)

func TestNewChapter(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	text := model.ChapterText{Verses: []model.Verse{{Number: "1", ID: "v1", Text: "Now ==the whole world== had one language"}}}
	current := model.Chapter{Aliases: model.Aliases{"An old name"}, Text: text}

	chapters, err := newChapter([]byte(`{"names": ["Genesis 11"]}`), map[string][]string{"aliases": {"names"}}, current, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Chapter{
		"genesis-11": {Aliases: model.Aliases{"Genesis 11"}, Text: text},
	}, chapters)
}

func TestChapterMapping(t *testing.T) {
	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	document, err := newDocument(brief.Brief{Chapter: "Genesis 11"}, &decisions.Decisions{})
	require.NoError(t, err)

	fields, err := mapFields(document, nil, allMappings.Chapter)
	require.NoError(t, err)
	assert.JSONEq(t, `{"aliases": ["Genesis 11"]}`, string(fields))
}
