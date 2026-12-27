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

func TestNewGroups(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		Groups: map[string]decision.Group{"Chaldeans": {}, "Hebrews": {}},
		Links: map[string]map[int][]decision.Link{
			"genesis-11": {28: {{Words: "Ur", Name: "Ur (city)"}, {Words: "Chaldeans", Name: "Chaldeans"}}},
			"genesis-14": {13: {{Words: "Hebrew", Name: "Hebrews"}}},
		},
	}

	groups, err := newGroups(&sources.Sources{}, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Group{"chaldeans": {}}, groups)
}
