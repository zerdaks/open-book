package model

import (
	"strings"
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

func TestVerse_Replace(t *testing.T) {
	link := func(l Link) string { return "<" + l.Note + " " + l.Text + ">" }

	verse := Verse{Text: "and [[terah|Terah]] took [[abraham|Abram]] his son"}
	assert.Equal(t, "AND <terah Terah> TOOK <abraham Abram> HIS SON", verse.Replace(link, strings.ToUpper))
	assert.Equal(t, "THEY SETTLED", Verse{Text: "they settled"}.Replace(link, strings.ToUpper))
}

func TestYear(t *testing.T) {
	assert.Equal(t, Year(-2000), Event{PointInTime: -2000}.Year())
	assert.Equal(t, Year(-1446), Period{StartTime: -1446, EndTime: -1406}.Year())
	assert.Zero(t, Event{}.Year())
}

func TestYear_String(t *testing.T) {
	assert.Equal(t, "1996 BC", Year(-1996).String())
	assert.Equal(t, "AD 30", Year(30).String())
	assert.Empty(t, Year(0).String())
}

func TestAliases_Name(t *testing.T) {
	assert.Equal(t, "Abraham", Aliases{"Abraham", "Abram"}.Name())
	assert.Empty(t, Aliases{}.Name())
}

func TestAliases_ShortName(t *testing.T) {
	assert.Equal(t, "Haran", Aliases{"Haran (city)", "Charran"}.ShortName())
	assert.Equal(t, "Canaan", Aliases{"Canaan"}.ShortName())
	assert.Empty(t, Aliases{}.ShortName())
}

func TestBorder_Reference(t *testing.T) {
	genesis := Link{Note: "genesis-10", Verse: "v19", Text: "Genesis 10:19–20"}
	numbers := Link{Note: "numbers-34", Verse: "v2", Text: "Numbers 34:2"}

	assert.Equal(t, "Genesis 10:19–20", Border{Verses: []Link{genesis}}.Reference())
	assert.Equal(t, "Genesis 10:19–20, Numbers 34:2", Border{Verses: []Link{genesis, numbers}}.Reference())
}

func TestPlace_HasSite(t *testing.T) {
	assert.True(t, Place{CoordinateLocation: []float64{36.8667, 39.0333}}.HasSite())
	assert.False(t, Place{CoordinateLocation: []float64{}}.HasSite())
}
