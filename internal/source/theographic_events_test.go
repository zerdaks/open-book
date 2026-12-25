package source

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadTheographicEvents(t *testing.T) {
	events, err := ReadTheographicEvents([]byte(`[
		{"id": "rec1", "createdTime": "not kept", "fields": {
			"title": "Exodus from Egypt", "startDate": "-1445", "duration": "1D",
			"participants": ["recPerson1", "recPerson2"], "groups": ["recGroup"], "locations": ["recPlace"],
			"partOf": ["rec3"], "predecessor": ["rec2"], "verses": ["recVerse1", "recVerse2"], "eventID": 1}},
		{"id": "rec2", "fields": {"title": "Jesus ascends to Heaven", "startDate": "0030-05-01", "duration": "1D", "verses": ["recVerse3"]}},
		{"id": "rec3"}
	]`))
	require.NoError(t, err)

	assert.Equal(t, []TheographicEvent{
		{ID: "rec1", Fields: TheographicEventFields{
			Title:        "Exodus from Egypt",
			StartDate:    "-1445",
			Duration:     "1D",
			Participants: []string{"recPerson1", "recPerson2"},
			Groups:       []string{"recGroup"},
			Locations:    []string{"recPlace"},
			PartOf:       []string{"rec3"},
			Predecessor:  []string{"rec2"},
			Verses:       []string{"recVerse1", "recVerse2"},
		}},
		{ID: "rec2", Fields: TheographicEventFields{
			Title: "Jesus ascends to Heaven", StartDate: "0030-05-01", Duration: "1D", Verses: []string{"recVerse3"},
		}},
		{ID: "rec3"},
	}, events)
}

func TestReadTheographicEvents_Refuses(t *testing.T) {
	for name, file := range map[string]string{
		"an empty file":      "",
		"not a list":         `{"id": "rec1"}`,
		"verses, not a list": `[{"id": "rec1", "fields": {"verses": "recVerse1"}}]`,
	} {
		_, err := ReadTheographicEvents([]byte(file))
		require.ErrorContains(t, err, "theographic-events.json", name)
	}
}

func TestReadTheographicEvents_EventLinksAreToEvents(t *testing.T) {
	for _, field := range []string{"partOf", "predecessor"} {
		_, err := ReadTheographicEvents([]byte(`[{"id": "rec1", "fields": {"` + field + `": ["rec2", "rec3"]}}, {"id": "rec2"}]`))
		require.ErrorIs(t, err, errNoEvent, field)
		require.EqualError(t, err, `theographic-events.json: rec1: link to an event that is not in the file: "rec3"`, field)
	}
}
