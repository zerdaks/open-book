package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVerse_Highlights(t *testing.T) {
	verse := Verse{Text: "Come, ==let us build== ==a city=="}
	assert.Equal(t, []string{"let us build", "a city"}, verse.Highlights())
	assert.Equal(t, "Come, let us build a city", verse.Plain())
}

func TestVerse_Parts(t *testing.T) {
	terah := Part{Text: "Terah", Link: &Link{Note: "terah", Text: "Terah"}}
	abram := Part{Text: "Abram", Link: &Link{Note: "abraham", Text: "Abram"}}
	highlighted := Part{Text: "Terah", Link: terah.Link, Highlighted: true}

	tests := map[string]struct {
		text string
		want []Part
	}{
		"text around links":         {"and [[terah|Terah]] took [[abraham|Abram]] his son", []Part{{Text: "and "}, terah, {Text: " took "}, abram, {Text: " his son"}}},
		"links at both ends":        {"[[terah|Terah]] took [[abraham|Abram]]", []Part{terah, {Text: " took "}, abram}},
		"no link":                   {"they settled", []Part{{Text: "they settled"}}},
		"a link in a highlight":     {"and ==[[terah|Terah]] took== his son", []Part{{Text: "and "}, highlighted, {Text: " took", Highlighted: true}, {Text: " his son"}}},
		"a link that is not closed": {"and [[terah", []Part{{Text: "and [[terah"}}},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.want, Verse{Text: test.text}.Parts())
		})
	}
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

func TestAliases_OtherNames(t *testing.T) {
	assert.Equal(t, []string{"Harran", "Charran"}, Aliases{"Haran (city)", "Harran", "Haran", "Charran"}.OtherNames())
	assert.Equal(t, []string{"Abram"}, Aliases{"Abraham", "Abram"}.OtherNames())
	assert.Equal(t, []string{}, Aliases{"Pharaoh (time of Abraham)", "Pharaoh"}.OtherNames(), "empty, not nil")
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
