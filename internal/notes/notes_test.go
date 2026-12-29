package notes

import (
	"io/fs"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

	schemas, err := model.LoadSchemas(model.SchemaFiles)
	require.NoError(t, err)

	require.NoError(t, Check(schemas, "people/lot.md", lot))

	err = Check(schemas, "people/abraham.md", []byte("---\ninstance_of: person\n---\n"))
	require.ErrorContains(t, err, "people/abraham.md: properties: ")
}
