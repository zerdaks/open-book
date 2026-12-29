package brief

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
)

func TestLoadChapter(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	loaded, err := LoadChapter(os.DirFS("../../docs/briefs"), chapter)
	require.NoError(t, err)
	assert.Equal(t, "Genesis 11", loaded.Chapter)

	_, err = LoadChapter(fstest.MapFS{}, chapter)
	require.ErrorIs(t, err, fs.ErrNotExist)

	_, err = LoadChapter(fstest.MapFS{"genesis-11.yaml": {Data: []byte("brief: [")}}, chapter)
	require.ErrorContains(t, err, "genesis-11.yaml: decoding: ")
}

func TestLoad(t *testing.T) {
	file, err := os.ReadFile("../../docs/briefs/genesis-11.yaml")
	require.NoError(t, err)

	loaded, err := Load(file)
	require.NoError(t, err)
	assert.Equal(t, "Genesis 11", loaded.Chapter)

	saved, err := Save(loaded)
	require.NoError(t, err)
	assert.Equal(t, string(file), string(saved))
}

func TestLoad_Problems(t *testing.T) {
	tests := map[string]string{
		"an empty file":    "",
		"not YAML":         "brief: [",
		"an unknown field": "brief: {chapter: Genesis 11, sources: []}",
	}

	for name, file := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Load([]byte(file))
			require.ErrorContains(t, err, "decoding: ")
		})
	}
}
