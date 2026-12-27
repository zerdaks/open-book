package write

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckPairs(t *testing.T) {
	document := []byte(`{
		"want": {
			"rec1": ["recTerah", "recHaran"],
			"Lot@Gen.11.27-2Pe": ["Haran@Gen.11.26-"]
		},
		"got": {
			"both": [["recTerah"], ["recHaran", "Haran@Gen.11.26-"]],
			"plain": ["recTerah", "recHaran"],
			"one": [["recHaran", "Haran@Gen.11.26-"]],
			"more": [["recTerah"], ["recHaran"], ["recNahor", "Nahor@Gen.11.26-Luk"]],
			"empty": [["recTerah"], ["recHaran"], []]
		}
	}`)

	const theographic, tipnr = "want.{theographic_id}", "want.{tipnr_id}"

	lot := map[string][]string{"theographic_id": {"rec1"}, "tipnr_id": {"Lot@Gen.11.27-2Pe"}}
	onlyTIPNR := map[string][]string{"tipnr_id": lot["tipnr_id"]}

	same := pathPair{"same", []string{theographic, tipnr}, []string{"got.both"}}

	require.NoError(t, checkPairs(document, lot, []pathPair{
		same,
		{"items of one value", []string{theographic}, []string{"got.plain"}},
		{"one of an item's values", []string{tipnr}, []string{"got.one"}},
		{"several paths to the items", []string{theographic}, []string{"got.none", "got.one", "got.plain"}},
		{"nothing in either", []string{"want.none"}, []string{"got.none"}},
	}))
	require.NoError(t, checkPairs(document, onlyTIPNR, []pathPair{{"none of one ID", []string{theographic, tipnr}, []string{"got.one"}}}))

	tests := map[string]pathPair{
		`father: missing: "recTerah"`:                        {"father", []string{theographic, tipnr}, []string{"got.one"}},
		`father: missing: "Haran@Gen.11.26-"`:                {"father", []string{tipnr}, []string{"got.none"}},
		`father: extra: ["recNahor", "Nahor@Gen.11.26-Luk"]`: {"father", []string{theographic}, []string{"got.more"}},
		`father: extra: []`:                                  {"father", []string{theographic}, []string{"got.empty"}},
		`father: extra: ["recHaran", "Haran@Gen.11.26-"]`:    {"father", []string{"want.none"}, []string{"got.one"}},
	}

	for want, pair := range tests {
		later := pathPair{"later", []string{theographic}, []string{"got.none"}}
		require.EqualError(t, checkPairs(document, lot, []pathPair{same, pair, later}), want)
	}
}
