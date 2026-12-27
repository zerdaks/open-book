package write

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/sources"
)

func TestNewPeople(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		People: map[string]decision.Person{"Haran (son of Terah)": {}},
		Links:  map[string]map[int][]decision.Link{"genesis-11": {28: {{Words: "Haran", Name: "Haran (son of Terah)"}}}},
	}

	people, err := newPeople(&sources.Sources{}, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Person{"haran-son-of-terah": {}}, people)
}
