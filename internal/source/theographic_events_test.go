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
			Dates:        TheographicEventDates{PointInTime: -1446},
		}},
		{ID: "rec2", Fields: TheographicEventFields{
			Title: "Jesus ascends to Heaven", StartDate: "0030-05-01", Duration: "1D", Verses: []string{"recVerse3"},
			Dates: TheographicEventDates{PointInTime: 30},
		}},
		{ID: "rec3"},
	}, events)
}

func TestReadTheographicEvents_Refuses(t *testing.T) {
	for name, file := range map[string]string{
		"an empty file":      "",
		"not a list":         `{"id": "rec1"}`,
		"a bad date":         `[{"id": "rec1", "fields": {"startDate": "30 AD"}}]`,
		"a bad duration":     `[{"id": "rec1", "fields": {"startDate": "30", "duration": "7 years"}}]`,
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

func TestTheographicEvent_Dates(t *testing.T) {
	tests := map[string]struct {
		start    TheographicDate
		duration string
		want     TheographicEventDates
	}{
		"Terah's lifetime": {"-2125", "205Y", TheographicEventDates{StartTime: -2126, EndTime: -1921}},
		"Abraham's birth":  {"-1995", "1D", TheographicEventDates{PointInTime: -1996}},
		"from BC to AD":    {"-4", "10Y", TheographicEventDates{StartTime: -5, EndTime: 6}},
		"ends in 1 BC":     {"-4", "4Y", TheographicEventDates{StartTime: -5, EndTime: -1}},
		"no duration":      {"30", "", TheographicEventDates{PointInTime: 30}},
		"years and months": {"-1011", "7Y6M", TheographicEventDates{StartTime: -1012, EndTime: -1005}},
		"half a year":      {"0053-09-01", "2.5Y", TheographicEventDates{StartTime: 53, EndTime: 55}},
		"18 months":        {"-587", "18M", TheographicEventDates{StartTime: -588, EndTime: -587}},
		"less than a year": {"-597", "3M10D", TheographicEventDates{PointInTime: -598}},
		"a year exactly":   {"30", "12M", TheographicEventDates{StartTime: 30, EndTime: 31}},
		"no start":         {"", "7Y", TheographicEventDates{}},
	}

	for name, test := range tests {
		dates, err := TheographicEvent{Fields: TheographicEventFields{StartDate: test.start, Duration: test.duration}}.Dates()
		require.NoError(t, err, name)
		assert.Equal(t, test.want, dates, name)
	}
}
