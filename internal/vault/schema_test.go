package vault

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the embedded notes.yaml loads, with every property and its inverses.
func TestLoadSchema_NotesYAML(t *testing.T) {
	s, err := loadSchema(notesSchema)
	require.NoError(t, err)

	assert.Len(t, s.properties, 31)
	assert.Equal(t, property{types: []string{person}, value: linkValue}, s.properties["father"])
	assert.Equal(t, "father and mother", s.inverses["children"])
	assert.Equal(t, "participant and location", s.inverses["events"])
	assert.Equal(t, `a link, such as "[[terah]]"`, s.forms[linkValue])
	assert.True(t, IsDate("start_time"))
	assert.False(t, IsDate("father"))
}

// validForms is the forms section of a schema that loads.
const validForms = `forms:
  link: a link
  links: links
  year: a year
  coordinates: coordinates
  confidence: a confidence
  count: a count
  texts: texts
  text: text
  certainty: a certainty
  item_id: an item ID
`

func TestLoadSchema_Errors(t *testing.T) {
	tests := []struct {
		name, schema, want string
	}{
		{
			"an unknown key",
			validForms + "properties:\n  father:\n    stored_in: [person]\n    value: link\n    inverse: child\n",
			"field inverse not found",
		},
		{
			"an unknown top-level key",
			validForms + "properties: {}\ntypes: []\n",
			"field types not found",
		},
		{
			"no stored_in",
			validForms + "properties:\n  father:\n    value: link\n",
			"father: has no stored_in",
		},
		{
			"an unknown note type",
			validForms + "properties:\n  father:\n    stored_in: [prophet]\n    value: link\n",
			`father: unknown note type "prophet"`,
		},
		{
			"no value",
			validForms + "properties:\n  father:\n    stored_in: [person]\n",
			"father: has no value",
		},
		{
			"a value of an unknown form",
			validForms + "properties:\n  father:\n    stored_in: [person]\n    value: person\n",
			`father: unknown form "person"`,
		},
		{
			"a malformed wikidata ID",
			validForms + "properties:\n  father:\n    stored_in: [person]\n    value: link\n    wikidata: [Q22]\n",
			`father: wikidata "Q22" is not a property ID`,
		},
		{
			"an unknown form",
			validForms + "  date: a date\nproperties: {}\n",
			`unknown form "date"`,
		},
		{
			"a form without its message",
			strings.Replace(validForms, "  year: a year\n", "", 1) + "properties: {}\n",
			`form "year" has no message`,
		},
		{
			"a derived name that is a property",
			validForms + "properties:\n  father:\n    stored_in: [person]\n    value: link\n    derived: [mother]\n" +
				"  mother:\n    stored_in: [person]\n    value: link\n",
			`"mother" is a property, so it cannot be derived`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadSchema([]byte(tt.schema))
			require.ErrorIs(t, err, errSchema)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}
