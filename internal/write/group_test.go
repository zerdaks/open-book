package write

import (
	"os"
	"testing"
	"testing/fstest"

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

	groups, err := newGroups(
		[]byte(`{"names": {"Chaldeans": "Q1"}}`),
		map[string][]string{"wikidata": {"names.{name}"}},
		allDecisions, chapter,
	)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Group{"chaldeans": {Wikidata: "Q1"}}, groups)
}

func TestGroupMapping(t *testing.T) {
	const chaldea = "Chaldea@Gen.11.28-Act"

	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{Groups: map[string]decision.Group{
		"Chaldeans": {TIPNRID: chaldea, Wikidata: "Q130293850"},
	}}

	// The Chaldeans' entry in TIPNR, without some of its forms.
	document, err := newDocument(brief.Brief{TIPNR: map[string]brief.TIPNREntry{chaldea: {TIPNREntry: source.TIPNREntry{
		ID:            chaldea,
		Kind:          "PLACE",
		OpenBibleName: "Chaldea",
		Forms: []source.TIPNRForm{
			{Significance: "Named", Names: []source.TIPNRName{
				{Name: "Chaldea,Chaldean", Translations: "ESV,NIV,KJV"},
				{Name: "Babylon,Babylonian", Translations: "NIV"},
				{Name: "Chaldee", Translations: "KJV"},
			}},
			{Significance: "Name combined", Names: []source.TIPNRName{
				{Name: "Leb-kamai", Translations: "ESV"},
				{Name: "Leb Kamai", Translations: "NIV"},
			}},
			{Significance: "Group", Names: []source.TIPNRName{
				{Name: "Chaldean", Translations: "ESV,KJV"},
				{Name: "astrologer", Translations: "NIV"},
				{Name: "Babylonian", Translations: "NIV"},
			}},
		},
	}}}}, allDecisions)
	require.NoError(t, err)

	ids := map[string][]string{"name": {"Chaldeans"}, "tipnr_id": {chaldea}}

	fields, err := mapFields(document, ids, allMappings.Group)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"aliases": ["Chaldeans", "Chaldean", "Babylonian"],
		"sources": ["TIPNR", "Wikidata"],
		"wikidata": "Q130293850",
		"tipnr_id": "Chaldea@Gen.11.28-Act"
	}`, string(fields))
}

func TestNewGroups_OnlyInTheographic(t *testing.T) {
	chapter, err := bible.ParseChapter("matthew-10")
	require.NoError(t, err)

	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		Groups: map[string]decision.Group{"Apostles": {TheographicID: decision.OneOrMore{"rec1"}}},
		Links:  map[string]map[int][]decision.Link{"matthew-10": {2: {{Words: "apostles", Name: "Apostles"}}}},
	}

	document, err := newDocument(brief.Brief{Theographic: brief.Theographic{Groups: map[string]source.TheographicGroup{
		"rec1": {ID: "rec1", Fields: source.TheographicGroupFields{Name: "Apostles"}},
	}}}, allDecisions)
	require.NoError(t, err)

	groups, err := newGroups(document, allMappings.Group, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Group{
		"apostles": {
			Aliases:       model.Aliases{"Apostles"},
			Sources:       []string{"Theographic Bible Metadata"},
			TheographicID: []string{"rec1"},
		},
	}, groups)
}

func TestNewGroups_PartOf(t *testing.T) {
	chapter, err := bible.ParseChapter("numbers-1")
	require.NoError(t, err)

	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	allDecisions, err := decisions.Load(fstest.MapFS{"numbers-1.yaml": {Data: []byte(`
groups:
  Tribe of Issachar:
    theographic_id: recad5Sz0E9gKbWYe
    wikidata: ~
    part_of: "[[nation-of-israel|Nation of Israel]]"
links:
  29:
    - tribe of Issachar: Tribe of Issachar
`)}})
	require.NoError(t, err)

	document, err := newDocument(brief.Brief{}, allDecisions)
	require.NoError(t, err)

	groups, err := newGroups(document, allMappings.Group, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, model.Link{Note: "nation-of-israel", Text: "Nation of Israel"}, groups["tribe-of-issachar"].PartOf)
}

func TestNewGroups_OnlyInWikidata(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		Groups: map[string]decision.Group{"Levites": {Wikidata: "Q1"}},
		Links:  map[string]map[int][]decision.Link{"genesis-11": {27: {{Words: "Levites", Name: "Levites"}}}},
	}

	document, err := newDocument(brief.Brief{}, allDecisions)
	require.NoError(t, err)

	groups, err := newGroups(document, allMappings.Group, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Group{"levites": {
		Aliases:  model.Aliases{"Levites"},
		Sources:  []string{"Wikidata"},
		Wikidata: "Q1",
	}}, groups)
}

func TestNewGroups_DoesNotFit(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	allDecisions := &decisions.Decisions{
		Groups: map[string]decision.Group{"Chaldeans": {}},
		Links:  map[string]map[int][]decision.Link{"genesis-11": {28: {{Words: "Chaldeans", Name: "Chaldeans"}}}},
	}

	_, err = newGroups([]byte(`{"ids": ["Q1", "Q2"]}`), map[string][]string{"wikidata": {"ids"}}, allDecisions, chapter)
	require.ErrorContains(t, err, "Chaldeans: ")
}
