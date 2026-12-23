package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChapter(t *testing.T) {
	_, err := LoadNote[Chapter](readSchemas(t).Chapter, readTestdata(t, "chapter.yaml"))
	require.NoError(t, err)
}
