package notes

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/model"
)

func TestLoad(t *testing.T) {
	_, err := Load(os.DirFS("../../vault"))
	require.NoError(t, err)
}

func TestNotes_Person(t *testing.T) {
	notes, err := Load(os.DirFS("../../vault"))
	require.NoError(t, err)

	terah, ok := notes.Person(notes.People["abraham"].Father)
	assert.True(t, ok)
	assert.Equal(t, "Terah (son of Nahor)", terah.Aliases.Name())

	_, ok = notes.Person(model.Link{Note: "nobody"})
	assert.False(t, ok)
}

func TestLoad_RefusesAMissingFolder(t *testing.T) {
	_, err := Load(os.DirFS("missing"))
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func TestCheck(t *testing.T) {
	lot, err := os.ReadFile("../../vault/people/lot.md")
	require.NoError(t, err)

	files := map[string][]byte{"people/lot.md": lot}
	require.NoError(t, Check(files))

	files["people/terah.md"] = []byte("Terah\n")
	files["places/ur.md"] = []byte("Ur\n")
	files["people/abraham.md"] = []byte("---\ninstance_of: person\n---\n")

	for range 10 { // map order varies
		require.ErrorContains(t, Check(files), "people/abraham.md: properties: ")
	}
}

func TestLoadChapter(t *testing.T) {
	chapter, err := bible.ParseChapter("1-samuel-3")
	require.NoError(t, err)

	const file = "bible/1-samuel/1-samuel-3.md"

	note, err := LoadChapter(fstest.MapFS{
		file:            {Data: []byte("---\naliases: [1 Samuel 3]\n---\n\n1 Samuel was ==a boy== ^v1\n")},
		"people/lot.md": {Data: []byte("a bad note")}, // not read
	}, chapter)
	require.NoError(t, err)
	assert.Equal(t, "1 Samuel 3", note.Aliases.Name())
	require.Len(t, note.Text.Verses, 1)
	assert.Equal(t, []string{"a boy"}, note.Text.Verses[0].Highlights())

	note, err = LoadChapter(fstest.MapFS{}, chapter) // no note yet
	require.NoError(t, err)
	assert.Empty(t, note)

	_, err = LoadChapter(fstest.MapFS{file: {Data: []byte("1 Samuel 3\n")}}, chapter)
	require.ErrorContains(t, err, file+": no properties")

	_, err = LoadChapter(fstest.MapFS{file: {Mode: fs.ModeDir}}, chapter)
	require.ErrorContains(t, err, "reading note: ")
}
