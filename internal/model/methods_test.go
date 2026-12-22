package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVerse_Highlights(t *testing.T) {
	verse := Verse{Text: "Come, ==let us build== ==a city=="}
	assert.True(t, verse.Highlighted())
	assert.Equal(t, []string{"let us build", "a city"}, verse.Highlights())
	assert.Equal(t, "Come, let us build a city", verse.Plain())

	assert.False(t, Verse{Text: "Come, let us build"}.Highlighted())
}

func TestYear(t *testing.T) {
	assert.Equal(t, -2000, Event{PointInTime: -2000}.Year())
	assert.Equal(t, -1446, Period{StartTime: -1446, EndTime: -1406}.Year())
	assert.Zero(t, Event{}.Year())
}

func TestAliases_Name(t *testing.T) {
	assert.Equal(t, "Abraham", Aliases{"Abraham", "Abram"}.Name())
	assert.Empty(t, Aliases{}.Name())
}

func TestPlace_HasSite(t *testing.T) {
	assert.True(t, Place{CoordinateLocation: []float64{36.8667, 39.0333}}.HasSite())
	assert.False(t, Place{CoordinateLocation: []float64{}}.HasSite())
}
