package write

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/source"
	"github.com/zerdaks/open-book/internal/write/mappings"
)

func TestNewPeriods(t *testing.T) {
	inChapter := map[string]source.TheographicEvent{"recTerah": {}, "recAbraham": {}}
	allDecisions := &decisions.Decisions{Periods: map[string]decision.Period{
		"Lifetime of Terah":   {TheographicID: []string{"recTerah"}},
		"Lifetime of Abraham": {TheographicID: []string{"recAbraham"}},
		"Lifetime of Isaac":   {TheographicID: []string{"recIsaac"}},
	}}

	periods, err := newPeriods(
		[]byte(`{"names": {"Lifetime of Terah": "Q1"}}`),
		map[string][]string{"wikidata": {"names.{name}"}},
		inChapter, allDecisions,
	)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Period{
		"lifetime-of-terah":   {Wikidata: "Q1"},
		"lifetime-of-abraham": {},
	}, periods)
}

func TestPeriodMapping(t *testing.T) {
	const lifetime = "recB5Rg7JlgsMcPyq"

	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{Periods: map[string]decision.Period{
		"Lifetime of Terah": {TheographicID: []string{lifetime}, Participant: []string{"[[terah-son-of-nahor]]"}},
	}}

	document, err := newDocument(brief.Brief{Theographic: brief.Theographic{Events: map[string]source.TheographicEvent{
		lifetime: {ID: lifetime, Fields: source.TheographicEventFields{
			Title: "Lifetime of Terah",
			Dates: source.TheographicEventDates{StartTime: -2126, EndTime: -1921},
		}},
	}}}, allDecisions)
	require.NoError(t, err)

	ids := map[string][]string{"name": {"Lifetime of Terah"}, "theographic_id": {lifetime}}

	fields, err := mapFields(document, ids, allMappings.Period)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"aliases": ["Lifetime of Terah"],
		"participant": ["[[terah-son-of-nahor]]"],
		"start_time": -2126,
		"end_time": -1921,
		"sources": ["Theographic Bible Metadata"],
		"theographic_id": ["recB5Rg7JlgsMcPyq"]
	}`, string(fields))
}
