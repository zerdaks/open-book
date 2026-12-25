package bible

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseChapter(t *testing.T) {
	tests := map[string]Chapter{
		"genesis-11":        {Book{"Genesis", "Gen", 50}, 11},
		"1-samuel-31":       {Book{"1 Samuel", "1Sam", 31}, 31},
		"song-of-solomon-1": {Book{"Song of Solomon", "Song", 8}, 1},
	}

	for name, want := range tests {
		chapter, err := ParseChapter(name)
		require.NoError(t, err)
		assert.Equal(t, want, chapter)
		assert.Equal(t, name, chapter.String())
	}

	for _, name := range []string{"genisis-11", "genesis", "genesis-0", "genesis-011", "genesis-99"} {
		_, err := ParseChapter(name)
		require.ErrorIs(t, err, errChapter, name)
	}
}

func TestChapter_Compare(t *testing.T) {
	genesis, exodus := Book{"Genesis", "Gen", 50}, Book{"Exodus", "Exod", 40}

	assert.Equal(t, -1, Chapter{genesis, 11}.Compare(Chapter{exodus, 1}))
	assert.Equal(t, 1, Chapter{genesis, 11}.Compare(Chapter{genesis, 2}))
}
