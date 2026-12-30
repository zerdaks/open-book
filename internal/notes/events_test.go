package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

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
