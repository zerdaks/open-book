package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestPlacesIn(t *testing.T) {
	canaan, judah := model.Link{Note: "canaan-land"}, model.Link{Note: "judah"}
	all := &Notes{Places: map[string]model.Place{
		"canaan-land": {},
		"judah":       {LocatedIn: canaan},
		"bethel":      {LocatedIn: canaan},
		"hebron":      {LocatedIn: judah},
	}}

	assert.Equal(t, []string{"bethel", "judah"}, names(all.PlacesIn("canaan-land")), "without hebron, in a place in it")
	assert.Empty(t, all.PlacesIn("hebron"))
}

func TestBornInAndDiedIn(t *testing.T) {
	ur, haran := model.Link{Note: "ur-city"}, model.Link{Note: "haran-city"}
	all := &Notes{People: map[string]model.Person{
		"abraham": {PlaceOfBirth: ur, DateOfBirth: -1996},
		"haran":   {PlaceOfBirth: ur, PlaceOfDeath: ur}, // no date of birth
		"nahor":   {PlaceOfBirth: ur, PlaceOfDeath: haran, DateOfBirth: -2000},
		"terah":   {PlaceOfDeath: haran, DateOfBirth: -2126},
	}}

	assert.Equal(t, []string{"nahor", "abraham", "haran"}, names(all.BornIn("ur-city")))
	assert.Empty(t, all.BornIn("haran-city"))
	assert.Equal(t, []string{"terah", "nahor"}, names(all.DiedIn("haran-city")))
	assert.Empty(t, all.DiedIn("canaan-land"))
}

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
