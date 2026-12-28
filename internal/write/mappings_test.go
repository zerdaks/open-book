package write

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadMappings(t *testing.T) {
	mappings, err := LoadMappings(os.DirFS("mappings"))
	require.NoError(t, err)
	assert.Equal(t, []string{"decisions.groups.{name}.wikidata"}, mappings.Group["wikidata"])
}

func TestLoadMappings_Refuses(t *testing.T) {
	_, err := LoadMappings(fstest.MapFS{})
	require.ErrorIs(t, err, fs.ErrNotExist)

	_, err = LoadMappings(fstest.MapFS{"group.yaml": {Data: []byte("wikidata: not a list")}})
	require.ErrorContains(t, err, "group.yaml: ")
}
