package brief

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
