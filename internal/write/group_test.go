package write

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/source"
	"github.com/zerdaks/open-book/internal/sources"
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

	groups, err := newGroups(&sources.Sources{}, allDecisions, chapter)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Group{"chaldeans": {}}, groups)
}

func TestGroupMap(t *testing.T) {
	const chaldea = "Chaldea@Gen.11.28-Act"

	file, err := os.ReadFile("maps/group.yaml")
	require.NoError(t, err)

	var groupMap map[string][]string
	require.NoError(t, yaml.Unmarshal(file, &groupMap))

	allDecisions, err := decisions.Load(os.DirFS("../../docs/decisions"))
	require.NoError(t, err)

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

	assert.Equal(t, map[string][]string{
		"aliases":  {"Chaldean", "astrologer", "Babylonian"},
		"wikidata": {"Q130293850"},
		"tipnr_id": {chaldea},
	}, mapFields(document, ids, groupMap))
}
