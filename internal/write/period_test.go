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

func TestNewPeriods(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allSources := &sources.Sources{
		TheographicVerses: map[string]source.TheographicVerse{
			"recGen11": theographicVerse("Gen.11.26"),
			"recGen25": theographicVerse("Gen.25.7"),
		},
		TheographicEvents: map[string]source.TheographicEvent{
			"recTerah":      theographicEvent([]string{"recGen11"}),
			"recBirth":      theographicEvent([]string{"recGen11"}, "recAbraham"),
			"recAbraham":    theographicEvent([]string{"recGen25"}, "recPatriarchs"),
			"recPatriarchs": theographicEvent([]string{"recGen25"}),
			"recDeath":      theographicEvent([]string{"recGen25"}, "recIsaac"),
			"recIsaac":      theographicEvent([]string{"recGen25"}),
		},
	}
	allDecisions := &decisions.Decisions{Periods: map[string]decision.Period{
		"Lifetime of Terah":   {TheographicID: []string{"recTerah"}},
		"Lifetime of Abraham": {TheographicID: []string{"recAbraham"}},
		"Time of patriarchs":  {TheographicID: []string{"recPatriarchs"}},
		"Lifetime of Isaac":   {TheographicID: []string{"recIsaac"}},
	}}

	periods, err := newPeriods([]byte(`{"names": {"Lifetime of Terah": "Q1"}}`), map[string][]string{"wikidata": {"names.{name}"}}, allSources, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Period{
		"lifetime-of-terah":   {Wikidata: "Q1"},
		"lifetime-of-abraham": {}, // his birth is part of it
		"time-of-patriarchs":  {}, // his lifetime is part of it
	}, periods)
}
