package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func names(links []model.Link) []string {
	names := make([]string, 0, len(links))
	for _, link := range links {
		names = append(names, link.Note)
	}

	return names
}

func TestEventsInOrder(t *testing.T) {
	early := []model.Link{{Note: "exodus-2", Verse: "v1"}, {Note: "genesis-11", Verse: "v9"}} // its first verse is last
	late := []model.Link{{Note: "genesis-11", Verse: "v10"}}
	all := &Notes{Events: map[string]model.Event{
		"ad":         {PointInTime: 30, Verses: early},
		"no-year":    {Verses: early},
		"same-b":     {PointInTime: -1921, Verses: late},
		"same-a":     {PointInTime: -1921, Verses: late},
		"same-first": {PointInTime: -1921, Verses: early},
		"span":       {StartTime: -2000, EndTime: -1900, Verses: late},
		"oldest":     {PointInTime: -2246, Verses: late},
	}}

	assert.Equal(t, []string{"oldest", "span", "same-first", "same-a", "same-b", "ad", "no-year"}, names(all.EventsInOrder()))
	assert.Equal(t, []model.Link{}, (&Notes{}).EventsInOrder())
}

func TestPeriodsInOrder(t *testing.T) {
	all := &Notes{Periods: map[string]model.Period{
		"b":       {StartTime: -1996, EndTime: -1821},
		"a":       {StartTime: -1996, EndTime: -1800},
		"no-year": {},
		"oldest":  {StartTime: -2446, EndTime: -1846},
	}}

	assert.Equal(t, []string{"oldest", "a", "b", "no-year"}, names(all.PeriodsInOrder()))
}

func TestInOrder_EventBeforePeriod(t *testing.T) {
	verses := []model.Link{{Note: "genesis-11", Verse: "v26"}}
	list := []dated{{"a-period", -1996, nil}, {"birth", -1996, verses}, {"undated-period", 0, nil}, {"undated-event", 0, verses}}

	assert.Equal(t, []string{"birth", "a-period", "undated-event", "undated-period"}, names(inOrder(list)))
}
