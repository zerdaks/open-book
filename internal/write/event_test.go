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
	"github.com/zerdaks/open-book/internal/sources"
)

func TestNewEvents(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-1")
	require.NoError(t, err)

	verse := func(osis string) source.TheographicVerse {
		return source.TheographicVerse{Fields: source.TheographicVerseFields{OSISRef: osis}}
	}
	event := func(verses ...string) source.TheographicEvent {
		return source.TheographicEvent{Fields: source.TheographicEventFields{Verses: verses}}
	}

	allSources := &sources.Sources{
		TheographicVerses: map[string]source.TheographicVerse{
			"recGen1": verse("Gen.1.1"), "recGen5": verse("Gen.5.32"), "recGen11": verse("Gen.11.9"),
		},
		TheographicEvents: map[string]source.TheographicEvent{
			"recCreation": event("recGen5", "recGen1"),
			"recBirth":    event("recGen5"),
			"recBabel":    event("recGen11"),
		},
	}
	allDecisions := &decisions.Decisions{Events: map[string]decision.Event{
		"Creation of all things": {TheographicID: []string{"recCreation"}},
		"Birth of Shem":          {TheographicID: []string{"recBirth"}},
		"Tower of Babel":         {TheographicID: []string{"recBabel"}},
	}}

	events, err := newEvents(allSources, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Event{"creation-of-all-things": {}}, events)
}
