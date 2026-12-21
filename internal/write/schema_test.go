package write

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the embedded decisions.yaml loads, with a rule for every field.
func TestLoadSchema_DecisionsYAML(t *testing.T) {
	s, err := loadSchema(decisionsSchema)
	require.NoError(t, err)

	assert.Equal(t, place, s.Sections["places"])
	assert.Equal(t, []string{"places"}, s.Fields["openbible"].In)
	assert.Equal(t, []string{"theographic_id", "tipnr_id", "wikipedia"}, s.NeedsOneOf)
	assert.Equal(t, []string{"verses", "wikidata"}, s.Fields["wikipedia"].Needs)
	assert.True(t, s.Forms["passage"].re.MatchString("Exod.19.1-Exod.24.11"))
	assert.False(t, s.Forms["passage"].re.MatchString("Genesis 15:7"))
	assert.True(t, s.Forms["tipnr_id"].re.MatchString("Haran@Gen.11.26-"))
	assert.True(t, s.Forms["tipnr_id"].re.MatchString("Tribe of Levi"))
}

func TestLoadSchema_Errors(t *testing.T) {
	valid := string(decisionsSchema)

	for _, test := range []struct{ old, replacement, want string }{
		{"  people: person\n", "  people: person\n  kings: person\n", `section "kings" is not the folder`},
		{"  people: person\n", "", "sections must list 5 note types"},
		{"    pattern: ^Q[1-9][0-9]*$\n", "    pattern: ^Q[\n", `form "item_id" needs a valid pattern`},
		{"    form: item_id\n", "    form: item\n", `wikidata: unknown form "item"`},
		{"  wikidata:\n", "  wikidata_id:\n", `field "wikidata" is missing`},
		{"    needs: [verses, wikidata]\n", "    needs: [verses, osm]\n", `wikipedia: needs unknown field "osm"`},
		{"    in: [places]\n    refused: only a place has openbible and site\n    description: >-\n      OpenBible",
			"    in: [cities]\n    refused: only a place has openbible and site\n    description: >-\n      OpenBible",
			`openbible: unknown section "cities"`},
		{"    refused: TIPNR does not list it\n", "", "tipnr_id: in and refused go together"},
		{"needs_one_of: [theographic_id, tipnr_id, wikipedia]", "needs_one_of: [theographic_id, osm]", `unknown field "osm"`},
		{"links: >-", "lines: >-", "field lines not found"},
	} {
		require.Equal(t, 1, strings.Count(valid, test.old), test.old)

		_, err := loadSchema([]byte(strings.Replace(valid, test.old, test.replacement, 1)))
		require.ErrorIs(t, err, errSchema, test.want)
		assert.ErrorContains(t, err, test.want)
	}
}
