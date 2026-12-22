package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChapter(t *testing.T) {
	_, err := loadNote[Chapter](readSchemas(t).Chapter.Head, readTestdata(t, "chapter.yaml"))
	require.NoError(t, err)
}
