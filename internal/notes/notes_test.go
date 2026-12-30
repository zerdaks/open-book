package notes

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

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

func TestLoad_Names(t *testing.T) {
	const end = "sources: [Wikidata]\nwikidata: Q1\n---\n"

	loaded, err := Load(fstest.MapFS{
		"people/shem.md":          {Data: []byte("---\naliases: [Shem]\ninstance_of: person\nfather: \"[[noah-son-of-lamech|Noah (son of Lamech)]]\"\n" + end)},
		"places/bethel.md":        {Data: []byte("---\naliases: [Bethel]\ninstance_of: place\nlocated_in: \"[[benjamin-land|Benjamin (land)]]\"\n" + end)},
		"groups/levites.md":       {Data: []byte("---\naliases: [Levites]\ninstance_of: group\npart_of: \"[[hebrews|Hebrews]]\"\n" + end)},
		"events/birth-of-shem.md": {Data: []byte("---\naliases: [Birth of Shem]\ninstance_of: event\nparticipant: [\"[[shem|Shem]]\"]\nverses: [\"[[genesis-5#^v32|Genesis 5:32]]\"]\n" + end)},
		"periods/exile.md":        {Data: []byte("---\naliases: [Exile]\ninstance_of: period\nfollows: \"[[kingdom|Kingdom]]\"\n" + end)},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"noah-son-of-lamech": "Noah (son of Lamech)",
		"benjamin-land":      "Benjamin (land)",
		"hebrews":            "Hebrews",
		"shem":               "Shem",
		"kingdom":            "Kingdom",
	}, loaded.Names)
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
}
