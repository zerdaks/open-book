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

func TestEventsInOrder_AfterTheOneItFollows(t *testing.T) {
	verse := func(chapter string) []model.Link { return []model.Link{{Note: chapter, Verse: "v1"}} }
	herod := model.Link{Note: "wise-men-visit-herod"}
	jesus := model.Link{Note: "birth-of-jesus"}
	all := &Notes{Events: map[string]model.Event{
		"birth-of-jesus":       {PointInTime: -4, Verses: verse("luke-2")},
		"flight-to-egypt":      {PointInTime: -3, Follows: herod, Verses: verse("matthew-2")},
		"undated-a":            {Follows: model.Link{Note: "undated-b"}, Verses: verse("genesis-1")},
		"undated-b":            {Verses: verse("genesis-2")},
		"wise-men-visit-herod": {PointInTime: -4, Follows: jesus, Location: []model.Link{{Note: "jerusalem"}}, Verses: verse("matthew-2")},
		"wise-men-visit-jesus": {PointInTime: -4, Follows: herod, Location: []model.Link{{Note: "jerusalem"}}, Verses: verse("matthew-1")},
	}}

	want := []string{"birth-of-jesus", "wise-men-visit-herod", "wise-men-visit-jesus", "flight-to-egypt", "undated-a", "undated-b"}
	assert.Equal(t, want, names(all.EventsInOrder()))
	assert.Equal(t, []string{"wise-men-visit-herod", "wise-men-visit-jesus"}, names(all.EventsAt("jerusalem")))

	loop := &Notes{Events: map[string]model.Event{
		"a": {PointInTime: -4, Follows: model.Link{Note: "b"}, Verses: verse("luke-2")},
		"b": {PointInTime: -4, Follows: model.Link{Note: "a"}, Verses: verse("luke-2")},
	}}
	assert.Len(t, loop.EventsInOrder(), 2, "each event once")
}

func TestEventsAt_AfterOneFollowedThroughAnother(t *testing.T) {
	verse := func(chapter string) []model.Link { return []model.Link{{Note: chapter, Verse: "v1"}} }
	bethlehem := []model.Link{{Note: "bethlehem"}}
	all := &Notes{Events: map[string]model.Event{
		"birth-of-jesus":       {PointInTime: -4, Location: bethlehem, Verses: verse("luke-2")},
		"wise-men-visit-herod": {PointInTime: -4, Follows: model.Link{Note: "birth-of-jesus"}, Verses: verse("matthew-2")},
		"wise-men-visit-jesus": {PointInTime: -4, Follows: model.Link{Note: "wise-men-visit-herod"}, Location: bethlehem, Verses: verse("matthew-2")},
	}}

	assert.Equal(t, []string{"birth-of-jesus", "wise-men-visit-jesus"}, names(all.EventsAt("bethlehem")))
}

func TestInOrder_UndatedStayLast(t *testing.T) {
	verses := []model.Link{{Note: "genesis-11", Verse: "v1"}}
	undated := model.Link{Note: "undated-b"}
	all := &Notes{
		Events: map[string]model.Event{
			"dated":     {PointInTime: -1996, Follows: undated, Verses: verses},
			"later":     {PointInTime: -1921, Verses: verses},
			"undated-a": {Follows: undated, Verses: verses},
			"undated-b": {Verses: verses},
		},
		Periods: map[string]model.Period{
			"dated":     {StartTime: -1996, Follows: undated},
			"later":     {StartTime: -1921},
			"undated-a": {Follows: undated},
			"undated-b": {},
		},
	}

	want := []string{"dated", "later", "undated-a", "undated-b"}
	assert.Equal(t, want, names(all.EventsInOrder()))
	assert.Equal(t, want, names(all.PeriodsInOrder()))
}

func TestPeriodsInOrder_AfterTheOneItFollows(t *testing.T) {
	all := &Notes{Periods: map[string]model.Period{
		"a": {StartTime: -1491, EndTime: -1451, Follows: model.Link{Note: "b"}},
		"b": {StartTime: -1491, EndTime: -1490},
	}}

	assert.Equal(t, []string{"b", "a"}, names(all.PeriodsInOrder()))
}

func TestEventsOf(t *testing.T) {
	abraham, hebrews := model.Link{Note: "abraham"}, model.Link{Note: "hebrews"}
	verses := []model.Link{{Note: "genesis-11", Verse: "v26"}}
	all := &Notes{
		Events: map[string]model.Event{
			"abraham-enters-canaan": {PointInTime: -1921, Participant: []model.Link{abraham}, Verses: verses},
			"birth-of-abraham":      {PointInTime: -1996, Participant: []model.Link{{Note: "terah"}, abraham}, Verses: verses},
			"exodus":                {PointInTime: -1491, Participant: []model.Link{hebrews}, Verses: verses},
			"flood":                 {PointInTime: -2348, Location: []model.Link{{Note: "ararat"}}, Verses: verses},
		},
		Periods: map[string]model.Period{"lifetime-of-sarah": {Participant: []model.Link{{Note: "sarah"}}}},
	}

	assert.Equal(t, []string{"birth-of-abraham", "abraham-enters-canaan"}, names(all.EventsOf("abraham")))
	assert.Equal(t, []string{"exodus"}, names(all.EventsOf("hebrews")))
	assert.Empty(t, all.EventsOf("sarah"), "only a period")
	assert.Empty(t, all.EventsOf("ararat"), "a location")
}

func TestPeriodsOf(t *testing.T) {
	abraham, hebrews := model.Link{Note: "abraham"}, model.Link{Note: "hebrews"}
	all := &Notes{
		Events: map[string]model.Event{"birth-of-sarah": {Participant: []model.Link{{Note: "sarah"}}}},
		Periods: map[string]model.Period{
			"a-sojourn":           {StartTime: -1921, EndTime: -1491, Participant: []model.Link{abraham, hebrews}},
			"lifetime-of-abraham": {StartTime: -1996, EndTime: -1821, Participant: []model.Link{abraham}},
		},
	}

	assert.Equal(t, []string{"lifetime-of-abraham", "a-sojourn"}, names(all.PeriodsOf("abraham")))
	assert.Equal(t, []string{"a-sojourn"}, names(all.PeriodsOf("hebrews")))
	assert.Empty(t, all.PeriodsOf("sarah"), "only an event")
}
