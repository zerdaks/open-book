package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestPartsOf(t *testing.T) {
	exodus, plagues := model.Link{Note: "exodus"}, model.Link{Note: "plagues"}
	verses := []model.Link{{Note: "exodus-7", Verse: "v14"}}
	all := &Notes{Events: map[string]model.Event{
		"exodus":       {PointInTime: -1491, Verses: verses},
		"a-sea-parted": {PointInTime: -1490, PartOf: exodus, Verses: verses},
		"plagues":      {PointInTime: -1491, PartOf: exodus, Verses: verses},
		"frogs":        {PointInTime: -1491, PartOf: plagues, Verses: verses},
	}}

	assert.Equal(t, []string{"plagues", "a-sea-parted"}, names(all.PartsOf("exodus")), "without frogs, part of a part")
	assert.Empty(t, all.PartsOf("frogs"))
}

func TestEventsFollowing(t *testing.T) {
	birth := model.Link{Note: "birth-of-peleg"}
	verses := []model.Link{{Note: "genesis-11", Verse: "v18"}}
	all := &Notes{Events: map[string]model.Event{
		"birth-of-peleg": {PointInTime: -2247, Verses: verses},
		"birth-of-reu":   {PointInTime: -2217, Follows: birth, Verses: verses},
		"a-death":        {PointInTime: -2008, Follows: birth, Verses: verses},
		"birth-of-serug": {PointInTime: -2185, Follows: model.Link{Note: "birth-of-reu"}, Verses: verses},
	}}

	assert.Equal(t, []string{"birth-of-reu", "a-death"}, names(all.EventsFollowing("birth-of-peleg")))
	assert.Empty(t, all.EventsFollowing("a-death"))
}

func TestPeriodsFollowing(t *testing.T) {
	sojourn := model.Link{Note: "sojourn"}
	all := &Notes{Periods: map[string]model.Period{
		"sojourn":    {StartTime: -1921, EndTime: -1491},
		"wilderness": {StartTime: -1491, EndTime: -1451, Follows: sojourn},
		"a-conquest": {StartTime: -1451, EndTime: -1444, Follows: sojourn},
	}}

	assert.Equal(t, []string{"wilderness", "a-conquest"}, names(all.PeriodsFollowing("sojourn")))
	assert.Empty(t, all.PeriodsFollowing("wilderness"))
}

func TestEventsIn(t *testing.T) {
	lifetime := model.Link{Note: "lifetime-of-terah"}
	verses := []model.Link{{Note: "genesis-11", Verse: "v24"}}
	all := &Notes{Events: map[string]model.Event{
		"birth-of-terah":   {PointInTime: -2126, TimePeriod: lifetime, Verses: verses},
		"a-death-of-terah": {PointInTime: -1921, TimePeriod: lifetime, Verses: verses},
		"tower-of-babel":   {PointInTime: -2246, Verses: verses},
	}}

	assert.Equal(t, []string{"birth-of-terah", "a-death-of-terah"}, names(all.EventsIn("lifetime-of-terah")))
	assert.Empty(t, all.EventsIn("lifetime-of-shem"))
}

func TestEventsBeside(t *testing.T) {
	genesis11 := model.Link{Note: "genesis-11", Verse: "v31", Text: "Genesis 11:31–32"}
	genesis12 := model.Link{Note: "genesis-12", Verse: "v1", Text: "Genesis 12:1–9"}
	later := model.Link{Note: "genesis-12", Verse: "v14", Text: "Genesis 12:14"}
	all := &Notes{Events: map[string]model.Event{
		"journey": {PointInTime: -1921, Verses: []model.Link{genesis11, genesis12, later}},
		"a-call":  {PointInTime: -1920, Verses: []model.Link{genesis12}},
	}}
	journey := model.Link{Note: "journey"}

	assert.Equal(t, []Passage{{journey, genesis12}, {model.Link{Note: "a-call"}, genesis12}},
		all.EventsBeside("genesis-12", "v1"))
	assert.Equal(t, []Passage{{journey, later}}, all.EventsBeside("genesis-12", "v14"))
	assert.Empty(t, all.EventsBeside("genesis-12", "v2"), "inside a passage")
}

func TestPeriodsBeside(t *testing.T) {
	at := func(period, verse string) model.Event {
		return model.Event{
			TimePeriod: model.Link{Note: period},
			Verses:     []model.Link{{Note: "genesis-11", Verse: "v30"}, {Note: "genesis-12", Verse: verse}},
		}
	}
	all := &Notes{
		Events: map[string]model.Event{
			"altar":   at("sojourn", "v9"),
			"tent":    at("sojourn", "v9"),
			"famine":  at("sojourn", "v10"),
			"journey": at("a-lifetime", "v9"),
			"flood":   at("no-note", "v9"),
			"undated": at("", "v9"),
		},
		Periods: map[string]model.Period{"sojourn": {StartTime: -1921}, "a-lifetime": {StartTime: -1900}},
	}

	assert.Equal(t, []string{"sojourn", "a-lifetime"}, names(all.PeriodsBeside("genesis-12", "v9")))
	assert.Empty(t, all.PeriodsBeside("genesis-12", "v10"), "sojourn starts at verse 9")
}
