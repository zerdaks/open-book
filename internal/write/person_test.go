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

func TestNewPeople(t *testing.T) {
	const (
		recNahor = "reco9eltuMG5wxarS"
		tipnr    = "Nahor@Gen.11.26-"
	)

	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		People: map[string]decision.Person{
			"Nahor (son of Terah)": {
				TheographicID: decision.OneOrMore{recNahor},
				TIPNRID:       tipnr,
				Wikidata:      "Q6323112",
				Father:        "[[terah-son-of-nahor]]",
				Spouse:        []string{"[[milcah-daughter-of-haran]]", "[[reumah]]"},
				PlaceOfBirth:  "[[ur-city]]",
				Uncertain:     []string{"[[reumah]]"},
			},
			"Reumah": {}, // not in the chapter
		},
		Links: map[string]map[int][]decision.Link{"genesis-11": {26: {{Words: "Nahor", Name: "Nahor (son of Terah)"}}}},
	}

	document, err := newDocument(brief.Brief{
		Theographic: brief.Theographic{People: map[string]source.TheographicPerson{
			recNahor: {ID: recNahor, Fields: source.TheographicPersonFields{Name: "Nahor", VerseCount: 10}},
		}},
		TIPNR: map[string]brief.TIPNREntry{tipnr: {TIPNREntry: source.TIPNREntry{ID: tipnr, Forms: []source.TIPNRForm{
			{Significance: "Named", Names: []source.TIPNRName{{Name: "Nahor"}, {Name: "Nachor"}}},
			{Significance: "Group", Names: []source.TIPNRName{{Name: "Nahorite"}}},
		}}}},
	}, allDecisions)
	require.NoError(t, err)

	people, err := newPeople(document, allMappings.Person, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Person{"nahor-son-of-terah": {
		Aliases:       model.Aliases{"Nahor (son of Terah)", "Nahor", "Nachor"},
		Father:        model.Link{Note: "terah-son-of-nahor"},
		Spouse:        []model.Link{{Note: "milcah-daughter-of-haran"}, {Note: "reumah"}},
		PlaceOfBirth:  model.Link{Note: "ur-city"},
		VerseCount:    10,
		Sources:       []string{"Theographic Bible Metadata", "TIPNR", "Wikidata"},
		Uncertain:     []model.Link{{Note: "reumah"}},
		Wikidata:      "Q6323112",
		TheographicID: []string{recNahor},
		TIPNRID:       tipnr,
	}}, people)
}

func TestNewPeople_OnlyInWikidata(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		People: map[string]decision.Person{"Lot": {Wikidata: "Q1"}},
		Links:  map[string]map[int][]decision.Link{"genesis-11": {27: {{Words: "Lot", Name: "Lot"}}}},
	}

	document, err := newDocument(brief.Brief{}, allDecisions)
	require.NoError(t, err)

	people, err := newPeople(document, allMappings.Person, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Person{"lot": {
		Aliases:  model.Aliases{"Lot"},
		Sources:  []string{"Wikidata"},
		Wikidata: "Q1",
	}}, people)
}

func TestNewPeople_DoesNotFit(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		People: map[string]decision.Person{"Lot": {}},
		Links:  map[string]map[int][]decision.Link{"genesis-11": {27: {{Words: "Lot", Name: "Lot"}}}},
	}

	_, err = newPeople([]byte(`{"ids": ["Q1", "Q2"]}`), map[string][]string{"wikidata": {"ids"}}, allDecisions, chapter)
	require.ErrorContains(t, err, "Lot: ")
}
