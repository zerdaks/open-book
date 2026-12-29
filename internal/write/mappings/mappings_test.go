package mappings

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	allMappings, err := Load(os.DirFS("."))
	require.NoError(t, err)
	assert.Equal(t, []string{"decisions.groups.{name}.wikidata"}, allMappings.Group["wikidata"])
}

func TestLoad_Refuses(t *testing.T) {
	_, err := Load(fstest.MapFS{})
	require.ErrorIs(t, err, fs.ErrNotExist)

	_, err = Load(fstest.MapFS{"group.yaml": {Data: []byte("wikidata: not a list")}})
	require.ErrorContains(t, err, "group.yaml: ")
}
