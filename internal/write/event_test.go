package write

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/source"
)

func TestNewEvents(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-1")
	require.NoError(t, err)

	inChapter := map[string]source.TheographicEvent{"recCreation": {}, "recBeginning": {}}
	allDecisions := &decisions.Decisions{Events: map[string]decision.Event{
		"Creation of all things": {TheographicID: []string{"recCreation"}},
		"The beginning":          {TheographicID: []string{"recBeginning"}},
		"Birth of Shem":          {TheographicID: []string{"recBirth"}},
		"Tower of Babel":         {TheographicID: []string{"recBabel"}},
	}}

	events, err := newEvents(inChapter, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Event{
		"creation-of-all-things": {},
		"the-beginning":          {},
	}, events)
}

func TestNewEvents_NotInTheographic(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-15")
	require.NoError(t, err)

	events, err := newEvents(nil, &decisions.Decisions{Events: map[string]decision.Event{
		"Covenant of the pieces": {Verses: []string{"Gen.15.7-21"}},
		"Giving of the law":      {Verses: []string{"Exod.19.1-24.11"}},
	}}, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Event{"covenant-of-the-pieces": {}}, events)

	_, err = newEvents(nil, &decisions.Decisions{Events: map[string]decision.Event{
		"Flood": {Verses: []string{"Gen.six.1"}},
	}}, chapter)
	require.ErrorContains(t, err, "Flood: chapter: ")
}
