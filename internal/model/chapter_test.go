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
