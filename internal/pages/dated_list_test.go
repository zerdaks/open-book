package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

func TestNewEvents(t *testing.T) {
	verses := []model.Link{{Note: "genesis-11", Verse: "v1"}}
	all := &notes.Notes{Events: map[string]model.Event{
		"birth-of-abraham": {Aliases: model.Aliases{"Birth of Abraham"}, PointInTime: -1996, Verses: verses},
		"creation":         {Aliases: model.Aliases{"Creation"}, Verses: verses},
		"death-of-reu":     {Aliases: model.Aliases{"Death of Reu"}, PointInTime: -1978, Verses: verses},
		"death-of-salah":   {Aliases: model.Aliases{"Death of Salah"}, PointInTime: -1878, Verses: verses},
	}}

	assert.Equal(t, DatedList{[]Century{
		{"20th century BC", []DatedEntry{
			{"Birth of Abraham", "/events/birth-of-abraham/", "1996 BC"},
			{"Death of Reu", "/events/death-of-reu/", "1978 BC"},
		}},
		{"19th century BC", []DatedEntry{{"Death of Salah", "/events/death-of-salah/", "1878 BC"}}},
		{"Undated", []DatedEntry{{"Creation", "/events/creation/", ""}}},
	}}, NewEvents(all))

	assert.Equal(t, DatedList{[]Century{}}, NewEvents(&notes.Notes{}), "empty, not nil")
}

func TestNewPeriods(t *testing.T) {
	all := &notes.Notes{Periods: map[string]model.Period{
		"lifetime-of-terah": {Aliases: model.Aliases{"Lifetime of Terah"}, StartTime: -2126, EndTime: -1921},
	}}

	assert.Equal(t, DatedList{[]Century{
		{"22nd century BC", []DatedEntry{{"Lifetime of Terah", "/periods/lifetime-of-terah/", "2126 BC to 1921 BC"}}},
	}}, NewPeriods(all), "by the century it starts in")

	assert.Equal(t, DatedList{[]Century{}}, NewPeriods(&notes.Notes{}), "empty, not nil")
}
