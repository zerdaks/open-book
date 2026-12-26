package legacywrite

import (
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/vault"
)

// every chapter's decisions file passes the form.
func TestDecisionsForm_AgentFiles(t *testing.T) {
	fsys := os.DirFS("../../docs/decisions")

	names, err := fs.Glob(fsys, "*.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, names)

	for _, name := range names {
		data, err := fs.ReadFile(fsys, name)
		require.NoError(t, err)

		assert.NoError(t, checkForm(decisionsForm, strings.TrimSuffix(name, ".yaml"), data), name)
	}
}

// each break of the form is reported on the entity or section that has it.
func TestDecisionsForm_Problems(t *testing.T) {
	for _, test := range []struct{ file, want string }{
		{"", ""},
		{"kings: {}\n", "genesis-12: cannot have kings"},
		{"people:\n  Lot: {wikidata: Q1}\n", `"Lot" has no theographic_id or tipnr_id`},
		{"people:\n  Lot: {theographic_id: rec1, wikipedia: Lot}\n", `"Lot" cannot have wikipedia`},
		{"people:\n  Lot: {theographic_id: [rec1, H5a]}\n", `"Lot" has theographic_id ["rec1", "H5a"], which is not a Theographic record ID`},
		{"places:\n  Ur: {tipnr_id: Ur@Gen.11.28-Neh, certainty: sure}\n", `"Ur" has certainty "sure", which is not "probable" or "possible"`},
		{"events:\n  Flood: {wikipedia: Flood, wikidata: Q1}\n", `"Flood" has wikipedia but no verses`},
		{"events:\n  Flood: {theographic_id: rec1, wikipedia: F, verses: Gen.6.1, wikidata: Q1}\n", `"Flood" has wikipedia, so it cannot have theographic_id`},
		{"links:\n  one: []\n", `links: has the key "one", which is not a verse number, such as 4`},
		{"links:\n  4:\n    - {Abram: Abraham, Lot: Lot}\n", `links 4 0: must be one link`},
		{"links:\n  4:\n    - {}\n", `links 4 0: must be one link`},
		{"links:\n  4:\n    - {\" \": Abraham}\n", `links 4 0: has the key " ", which is not words of the translation, such as Abram`},
		{"links:\n  4:\n    - {\"\": Abraham}\n", `links 4 0: has the key "", which is not words of the translation`},
		{"links:\n  4:\n    - {~: Abraham}\n", `links 4 0: has the key "", which is not words of the translation`},
		{"skip:\n  rec1: always\n", `skip: has rec1 "always", which is not "everywhere", or a list of the chapter's verse numbers`},
	} {
		err := checkForm(decisionsForm, "genesis-12", []byte(test.file))
		if test.want == "" {
			assert.NoError(t, err, test.file)
		} else {
			assert.ErrorContains(t, err, test.want, test.file)
		}
	}
}

// each fact listed as blank is a property its note type stores.
func TestBlankable_NamedBySchemas(t *testing.T) {
	for _, row := range blankable {
		for _, property := range row.properties {
			assert.True(t, vault.Stores(string(row.kind), property), "%s: %s", row.kind, property)
		}
	}
}
