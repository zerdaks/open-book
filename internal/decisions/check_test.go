package decisions

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheck_IDsDiffer(t *testing.T) {
	require.NoError(t, check(t, `
places: {Chaldea: {tipnr_id: Chaldea@Gen.11.28-Act}}
groups: {Chaldeans: {tipnr_id: Chaldea@Gen.11.28-Act}}
`), "a group and a place")

	tests := map[string]string{
		"theographic_id": "people: {Abraham: {theographic_id: rec1}, Abram: {theographic_id: [rec2, rec1]}}",
		"tipnr_id":       "people: {Abraham: {tipnr_id: Abraham@Gen.11.26}, Abram: {tipnr_id: Abraham@Gen.11.26}}",
		"openbible":      "places: {Babel: {theographic_id: rec1, openbible: a1}, Babylon: {theographic_id: rec2, openbible: a1}}",
		"wikidata":       "groups: {Hebrews: {theographic_id: rec1, wikidata: Q1}, Israelites: {theographic_id: rec2, wikidata: Q1}}",
		"event, period":  "{events: {Exile: {theographic_id: rec1}}, periods: {Time of exile: {theographic_id: rec1}}}",
	}

	for name, data := range tests {
		require.ErrorIs(t, check(t, data), errSharedID, name)
	}
}

func TestCheck_SharedNamesAreQualified(t *testing.T) {
	require.NoError(t, check(t, `
people: {Haran (son of Terah): {theographic_id: rec1}}
places: {Haran (city): {theographic_id: rec2}}
`))

	require.ErrorIs(t, check(t, "places: {Haran: {theographic_id: rec1}, Haran (city): {theographic_id: rec2}}"), errUnqualified)
	require.ErrorIs(t, check(t, `
places: {Haran (city): {theographic_id: rec1}}
groups: {Haran: {theographic_id: rec2}}
`), errUnqualified, "of different types")
}

func TestCheck_LinkedNamesHaveEntries(t *testing.T) {
	require.NoError(t, check(t, "links: {4: [Israel: ~]}"), "no name")
	require.NoError(t, check(t, "links: {4: [Abram: Abraham]}", "people: {Abraham: {theographic_id: rec1}}"), "in another chapter")

	err := check(t, "links: {4: [Abram: Abrham]}", "people: {Abraham: {theographic_id: rec1}}")
	require.ErrorIs(t, err, errNoEntry)
	require.ErrorContains(t, err, `genesis-1: verse 4: no entry for the name: "Abrham"`)
}

func TestCheck_SamePlacesHaveEntries(t *testing.T) {
	shinar := "places: {Shinar: {theographic_id: rec1, said_to_be_the_same_as: [Babylon]}}"

	require.NoError(t, check(t, shinar, "places: {Babylon: {theographic_id: rec2}}"), "in another chapter")
	require.ErrorIs(t, check(t, shinar), errNoPlace)
	require.ErrorIs(t, check(t, shinar, "groups: {Babylon: {theographic_id: rec2}}"), errNoPlace, "not a place")
}

func TestCheck_EntriesAreNotSkipped(t *testing.T) {
	abraham := "people: {Abraham: {theographic_id: rec1}}"

	require.NoError(t, check(t, abraham, "skip: {rec1: [2]}"), "in some verses")
	require.ErrorIs(t, check(t, abraham, "skip: {rec1: everywhere}"), errSkipped)
}

func TestCheck_FamilyChoicesAgree(t *testing.T) {
	good := map[string]string{
		"both":      "people: {Abraham: {theographic_id: rec1, choose: {spouse: [Sarah]}}, Sarah: {theographic_id: rec2, choose: {spouse: [Abraham]}}}",
		"no choice": "people: {Abraham: {theographic_id: rec1, choose: {spouse: [Sarah]}}, Sarah: {theographic_id: rec2}}",
		"no entry":  "people: {Abraham: {theographic_id: rec1, choose: {spouse: [Sarah]}}}",
	}
	for name, data := range good {
		require.NoError(t, check(t, data), name)
	}

	bad := map[string]string{
		"spouse":       "people: {Abraham: {theographic_id: rec1, choose: {spouse: [Sarah]}}, Sarah: {theographic_id: rec2, choose: {spouse: [Lot]}}}",
		"empty choice": "people: {Abraham: {theographic_id: rec1, choose: {spouse: [Sarah]}}, Sarah: {theographic_id: rec2, choose: {spouse: []}}}",
		"sibling":      "people: {Abraham: {theographic_id: rec1, choose: {sibling: [Nahor]}}, Nahor: {theographic_id: rec2, choose: {sibling: []}}}",
	}
	for name, data := range bad {
		require.ErrorIs(t, check(t, data), errOneSided, name)
	}
}

// check loads each file as a chapter, from Genesis 1, and checks them together.
func check(t *testing.T, files ...string) error {
	t.Helper()

	names := []string{"genesis-1.yaml", "genesis-2.yaml"}
	chapters := map[string]string{}

	for i, data := range files {
		chapters[names[i]] = data
	}

	all, err := load(chapters)
	require.NoError(t, err)

	return all.Check()
}
