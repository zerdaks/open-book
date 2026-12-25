package source

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadTheographicVerses(t *testing.T) {
	verses, err := ReadTheographicVerses([]byte(`[
		{"id": "rec1", "createdTime": "not kept", "fields": {
			"osisRef": "Gen.12.4", "people": ["recPerson1", "recPerson2"], "peopleGroups": ["recGroup"], "places": ["recPlace"], "event": ["recEvent"],
			"verseText": "not kept"}},
		{"id": "rec2", "fields": {"osisRef": "Gen.12.5"}}
	]`))
	require.NoError(t, err)

	assert.Equal(t, []TheographicVerse{
		{ID: "rec1", Fields: TheographicVerseFields{
			OSISRef: "Gen.12.4",
			People:  []string{"recPerson1", "recPerson2"},
			Groups:  []string{"recGroup"},
			Places:  []string{"recPlace"},
			Events:  []string{"recEvent"},
		}},
		{ID: "rec2", Fields: TheographicVerseFields{OSISRef: "Gen.12.5"}},
	}, verses)
}

func TestReadTheographicVerses_Refuses(t *testing.T) {
	for name, file := range map[string]string{
		"an empty file":      "",
		"not a list":         `{"id": "rec1"}`,
		"people, not a list": `[{"id": "rec1", "fields": {"people": "recPerson1"}}]`,
	} {
		_, err := ReadTheographicVerses([]byte(file))
		require.ErrorContains(t, err, "theographic-verses.json", name)
	}
}
