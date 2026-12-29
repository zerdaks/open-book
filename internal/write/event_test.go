package write

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/source"
	"github.com/zerdaks/open-book/internal/write/mappings"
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

	events, err := newEvents(
		[]byte(`{"names": {"The beginning": "Q1"}}`),
		map[string][]string{"wikidata": {"names.{name}"}},
		inChapter, allDecisions, chapter,
	)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Event{
		"creation-of-all-things": {},
		"the-beginning":          {Wikidata: "Q1"},
	}, events)
}

func TestNewEvents_NotInTheographic(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-15")
	require.NoError(t, err)

	events, err := newEvents([]byte(`{}`), nil, nil, &decisions.Decisions{Events: map[string]decision.Event{
		"Covenant of the pieces": {Verses: []string{"[[genesis-15#^v7|Genesis 15:7–21]]"}},
		"Giving of the law":      {Verses: []string{"[[exodus-19#^v1|Exodus 19:1–25]]"}},
	}}, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Event{"covenant-of-the-pieces": {}}, events)
}

func TestEventMapping(t *testing.T) {
	const birth = "recXveJRjCtPNMLqs"

	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{Events: map[string]decision.Event{
		"Birth of Abraham": {
			TheographicID: []string{birth},
			Participant:   []string{"[[abraham]]", "[[terah-son-of-nahor]]"},
			Location:      []string{"[[ur-city]]"},
			TimePeriod:    "[[lifetime-of-abraham]]",
			Follows:       "[[birth-of-terah]]",
		},
	}}

	document, err := newDocument(brief.Brief{Theographic: brief.Theographic{Events: map[string]source.TheographicEvent{
		birth: {ID: birth, Fields: source.TheographicEventFields{
			Title:  "Birth of Abraham",
			Dates:  source.TheographicEventDates{PointInTime: -1996},
			Verses: []string{"[[genesis-11#^v26|Genesis 11:26–27]]"},
		}},
	}}}, allDecisions)
	require.NoError(t, err)

	ids := map[string][]string{"name": {"Birth of Abraham"}, "theographic_id": {birth}}

	fields, err := mapFields(document, ids, allMappings.Event)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"aliases": ["Birth of Abraham"],
		"participant": ["[[abraham]]", "[[terah-son-of-nahor]]"],
		"location": ["[[ur-city]]"],
		"time_period": "[[lifetime-of-abraham]]",
		"follows": "[[birth-of-terah]]",
		"verses": ["[[genesis-11#^v26|Genesis 11:26–27]]"],
		"point_in_time": -1996,
		"sources": ["Theographic Bible Metadata"],
		"theographic_id": ["recXveJRjCtPNMLqs"]
	}`, string(fields))
}

func TestEventMapping_NotInTheographic(t *testing.T) {
	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	document, err := newDocument(brief.Brief{}, &decisions.Decisions{Events: map[string]decision.Event{
		"Covenant of the pieces": {
			Verses:   []string{"[[genesis-15#^v7|Genesis 15:7–21]]"},
			Wikidata: "Q5179022",
		},
	}})
	require.NoError(t, err)

	ids := map[string][]string{"name": {"Covenant of the pieces"}, "theographic_id": nil}

	fields, err := mapFields(document, ids, allMappings.Event)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"aliases": ["Covenant of the pieces"],
		"verses": ["[[genesis-15#^v7|Genesis 15:7–21]]"],
		"sources": ["Wikidata"],
		"wikidata": "Q5179022"
	}`, string(fields))
}
