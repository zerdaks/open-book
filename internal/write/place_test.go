package write

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
)

func TestNewPlaces(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		Places: map[string]decision.Place{"Haran (city)": {}},
		Links:  map[string]map[int][]decision.Link{"genesis-11": {28: {{Words: "Haran", Name: "Haran (city)"}}}},
	}

	places, err := newPlaces(allDecisions, chapter)
	require.NoError(t, err)
	assert.Empty(t, places, "no blank note")
}
