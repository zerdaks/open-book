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

func TestNewPlaces(t *testing.T) {
	const (
		recHaran  = "recyuzIRhPm1IFEu0"
		tipnr     = "Haran@Gen.11.31-Act"
		openBible = "a6d9af3"
	)

	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		Places: map[string]decision.Place{
			"Haran (city)": {
				TheographicID: decision.OneOrMore{recHaran},
				TIPNRID:       tipnr,
				Wikidata:      "Q3660711",
				OpenBible:     openBible,
				Site:          "mc9a69d",
				LocatedIn:     "[[aram]]",
			},
			"Negev": {}, // not in the chapter
		},
		Links: map[string]map[int][]decision.Link{"genesis-11": {31: {{Words: "Haran", Name: "Haran (city)"}}}},
	}

	document, err := newDocument(brief.Brief{
		Theographic: brief.Theographic{Places: map[string]source.TheographicPlace{
			recHaran: {ID: recHaran, Fields: source.TheographicPlaceFields{
				ESVName: "Haran", KJVName: "Charran", DisplayTitle: "Haran (Aram)", VerseCount: 10,
			}},
		}},
		TIPNR: map[string]brief.TIPNREntry{tipnr: {TIPNREntry: source.TIPNREntry{ID: tipnr, Forms: []source.TIPNRForm{
			{Significance: "Named", Names: []source.TIPNRName{{Name: "Haran"}, {Name: "Harran"}}},
		}}}},
		OpenBible: brief.OpenBible{AncientPlaces: map[string]source.AncientPlace{openBible: {
			ID: openBible, Types: []string{"settlement"},
			Sites: []source.Site{
				{ID: "m1", Score: source.Score{Total: 5}, Locations: []source.Location{{LatLon: source.LatLon{1, 2}}}},
				{ID: "mc9a69d", Score: source.Score{Total: 922}, Locations: []source.Location{{LatLon: source.LatLon{36.864444, 39.032778}}}},
			},
		}}},
	}, allDecisions)
	require.NoError(t, err)

	places, err := newPlaces(document, allMappings.Place, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Place{"haran-city": {
		Aliases:              model.Aliases{"Haran (city)", "Haran", "Charran", "Harran"},
		LocatedIn:            model.Link{Note: "aram"},
		PlaceType:            []string{"settlement"},
		CoordinateLocation:   model.Coordinates{36.864444, 39.032778},
		CoordinateConfidence: 922,
		VerseCount:           10,
		Sources:              []string{"Theographic Bible Metadata", "OpenBible.info Bible Geocoding", "TIPNR", "Wikidata"},
		Wikidata:             "Q3660711",
		TheographicID:        []string{recHaran},
		TIPNRID:              tipnr,
	}}, places)
}

func TestNewPlaces_OnlyInWikidata(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		Places: map[string]decision.Place{"Ur": {Wikidata: "Q1"}},
		Links:  map[string]map[int][]decision.Link{"genesis-11": {27: {{Words: "Ur", Name: "Ur"}}}},
	}

	document, err := newDocument(brief.Brief{}, allDecisions)
	require.NoError(t, err)

	places, err := newPlaces(document, allMappings.Place, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Place{"ur": {
		Aliases:  model.Aliases{"Ur"},
		Sources:  []string{"Wikidata"},
		Wikidata: "Q1",
	}}, places)
}

func TestNewPlaces_DoesNotFit(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		Places: map[string]decision.Place{"Shinar": {}},
		Links:  map[string]map[int][]decision.Link{"genesis-11": {2: {{Words: "Shinar", Name: "Shinar"}}}},
	}

	_, err = newPlaces([]byte(`{"ids": ["Q1", "Q2"]}`), map[string][]string{"wikidata": {"ids"}}, allDecisions, chapter)
	require.ErrorContains(t, err, "Shinar: ")
}
