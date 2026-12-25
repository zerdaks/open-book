package source

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadTheographicGroups(t *testing.T) {
	groups, err := ReadTheographicGroups([]byte(`[
		{"id": "rec1", "createdTime": "not kept", "fields": {
			"groupName": "Tribe of Levi", "members": ["recPerson1", "recPerson2"], "partOf": ["rec2"], "events": "not kept"}},
		{"id": "rec2", "fields": {"groupName": "Nation of Israel"}}
	]`))
	require.NoError(t, err)

	assert.Equal(t, []TheographicGroup{
		{ID: "rec1", Fields: TheographicGroupFields{
			Name:    "Tribe of Levi",
			Members: []string{"recPerson1", "recPerson2"},
			PartOf:  []string{"rec2"},
		}},
		{ID: "rec2", Fields: TheographicGroupFields{Name: "Nation of Israel"}},
	}, groups)
}

func TestReadTheographicGroups_Refuses(t *testing.T) {
	for name, file := range map[string]string{
		"an empty file":       "",
		"not a list":          `{"id": "rec1"}`,
		"members, not a list": `[{"id": "rec1", "fields": {"members": "recPerson1"}}]`,
	} {
		_, err := ReadTheographicGroups([]byte(file))
		require.ErrorContains(t, err, "theographic-people-groups.json", name)
	}
}

func TestReadTheographicGroups_GroupLinksAreToGroups(t *testing.T) {
	_, err := ReadTheographicGroups([]byte(`[{"id": "rec1", "fields": {"partOf": ["rec2", "rec3"]}}, {"id": "rec2"}]`))
	require.ErrorIs(t, err, errNoGroup)
	require.EqualError(t, err, `theographic-people-groups.json: rec1: link to a group that is not in the file: "rec3"`)
}
