package write

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/source"
)

func TestNewPeriods(t *testing.T) {
	inChapter := map[string]source.TheographicEvent{"recTerah": {}, "recAbraham": {}}
	allDecisions := &decisions.Decisions{Periods: map[string]decision.Period{
		"Lifetime of Terah":   {TheographicID: []string{"recTerah"}},
		"Lifetime of Abraham": {TheographicID: []string{"recAbraham"}},
		"Lifetime of Isaac":   {TheographicID: []string{"recIsaac"}},
	}}

	periods, err := newPeriods([]byte(`{"names": {"Lifetime of Terah": "Q1"}}`), map[string][]string{"wikidata": {"names.{name}"}}, inChapter, allDecisions)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Period{
		"lifetime-of-terah":   {Wikidata: "Q1"},
		"lifetime-of-abraham": {},
	}, periods)
}
