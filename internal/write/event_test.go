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

	allSources := &sources.Sources{
		TheographicVerses: map[string]source.TheographicVerse{
			"recGen1": theographicVerse("Gen.1.1"), "recGen5": theographicVerse("Gen.5.32"), "recGen11": theographicVerse("Gen.11.9"),
		},
		TheographicEvents: map[string]source.TheographicEvent{
			"recCreation":  theographicEvent([]string{"recGen5", "recGen1"}, "recBeginning"),
			"recBeginning": theographicEvent(nil),
			"recBirth":     theographicEvent([]string{"recGen5"}),
			"recBabel":     theographicEvent([]string{"recGen11"}),
		},
	}
	allDecisions := &decisions.Decisions{Events: map[string]decision.Event{
		"Creation of all things": {TheographicID: []string{"recCreation"}},
		"The beginning":          {TheographicID: []string{"recBeginning"}},
		"Birth of Shem":          {TheographicID: []string{"recBirth"}},
		"Tower of Babel":         {TheographicID: []string{"recBabel"}},
	}}

	events, err := newEvents(allSources, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Event{
		"creation-of-all-things": {},
		"the-beginning":          {}, // creation is part of it
	}, events)
}

func theographicVerse(osis string) source.TheographicVerse {
	return source.TheographicVerse{Fields: source.TheographicVerseFields{OSISRef: osis}}
}

func theographicEvent(verses []string, partOf ...string) source.TheographicEvent {
	return source.TheographicEvent{Fields: source.TheographicEventFields{Verses: verses, PartOf: partOf}}
}

func TestNewEvents_NotInTheographic(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-15")
	require.NoError(t, err)

	events, err := newEvents(&sources.Sources{}, &decisions.Decisions{Events: map[string]decision.Event{
		"Covenant of the pieces": {Verses: []string{"Gen.15.7-21"}},
		"Giving of the law":      {Verses: []string{"Exod.19.1-24.11"}},
	}}, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Event{"covenant-of-the-pieces": {}}, events)

	_, err = newEvents(&sources.Sources{}, &decisions.Decisions{Events: map[string]decision.Event{
		"Flood": {Verses: []string{"Gen.six.1"}},
	}}, chapter)
	require.ErrorContains(t, err, "Flood: chapter: ")
}
