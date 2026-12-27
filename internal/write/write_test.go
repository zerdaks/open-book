package write

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func TestNewNotes(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	made, err := NewNotes(&sources.Sources{}, &decisions.Decisions{}, Maps{}, model.Chapter{}, chapter)
	require.NoError(t, err)

	// Nothing is made yet.
	assert.Empty(t, made.People)
	assert.Empty(t, made.Places)
	assert.Empty(t, made.Groups)
	assert.Empty(t, made.Events)
	assert.Empty(t, made.Periods)
	assert.Empty(t, made.Chapters)
}
