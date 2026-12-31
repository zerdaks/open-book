package notes

import (
	"io/fs"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/model"
)

func TestNotes_Person(t *testing.T) {
	notes := &Notes{People: map[string]model.Person{
		"abraham":            {Father: model.Link{Note: "terah-son-of-nahor"}},
		"terah-son-of-nahor": {Aliases: model.Aliases{"Terah (son of Nahor)"}},
	}}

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
	schemas, err := model.LoadSchemas(model.SchemaFiles)
	require.NoError(t, err)

	lot := "---\naliases: [Lot]\ninstance_of: person\nsources: [Wikidata]\nwikidata: Q40574\n---\n"
	require.NoError(t, Check(schemas, "people/lot.md", []byte(lot)))

	err = Check(schemas, "people/abraham.md", []byte("---\ninstance_of: person\n---\n"))
	require.ErrorContains(t, err, "people/abraham.md: properties: ")

	err = Check(schemas, "claims/babylon.md", []byte("---\ninstance_of: claim\n---\n"))
	require.ErrorContains(t, err, "claims/babylon.md: properties: ")
}
