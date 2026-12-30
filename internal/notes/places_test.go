package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestEventsAt(t *testing.T) {
	canaan, haran := model.Link{Note: "canaan-land"}, model.Link{Note: "haran-city"}
	verse := func(id string) []model.Link { return []model.Link{{Note: "genesis-11", Verse: id}} }
	all := &Notes{Events: map[string]model.Event{
		"death-of-terah":        {PointInTime: -1921, Location: []model.Link{haran}, Verses: verse("v32")},
		"enters-canaan":         {PointInTime: -1921, Location: []model.Link{canaan, haran}, Verses: verse("v31")},
		"a-late-event":          {PointInTime: -1900, Location: []model.Link{haran}, Verses: verse("v1")},
		"haran-is-only-present": {PointInTime: -2000, Participant: []model.Link{haran}, Verses: verse("v1")},
	}}

	assert.Equal(t, []string{"enters-canaan", "death-of-terah", "a-late-event"}, names(all.EventsAt("haran-city")))
	assert.Equal(t, []string{"enters-canaan"}, names(all.EventsAt("canaan-land")))
	assert.Empty(t, all.EventsAt("ur-city"))
}
