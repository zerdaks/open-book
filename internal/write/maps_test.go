package write

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadMaps(t *testing.T) {
	maps, err := LoadMaps(os.DirFS("maps"))
	require.NoError(t, err)
	assert.Equal(t, []string{"decisions.groups.{name}.wikidata"}, maps.Group["wikidata"])
}

func TestLoadMaps_Refuses(t *testing.T) {
	_, err := LoadMaps(fstest.MapFS{})
	require.ErrorIs(t, err, fs.ErrNotExist)

	_, err = LoadMaps(fstest.MapFS{"group.yaml": {Data: []byte("wikidata: not a list")}})
	require.ErrorContains(t, err, "group.yaml: ")
}
