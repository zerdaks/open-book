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
		{"20th century BC", []ListedEntry{
			{DatedEntry: DatedEntry{"Birth of Abraham", "/events/birth-of-abraham/", "1996 BC"}},
			{DatedEntry: DatedEntry{"Death of Reu", "/events/death-of-reu/", "1978 BC"}},
		}},
		{"19th century BC", []ListedEntry{{DatedEntry: DatedEntry{"Death of Salah", "/events/death-of-salah/", "1878 BC"}}}},
		{"Undated", []ListedEntry{{DatedEntry: DatedEntry{"Creation", "/events/creation/", ""}}}},
	}}, NewEvents(all))

	assert.Equal(t, DatedList{[]Century{}}, NewEvents(&notes.Notes{}), "empty, not nil")
}

func TestNewEventsInsideBiggerOnes(t *testing.T) {
	verses := []model.Link{{Note: "genesis-7", Verse: "v1"}}
	event := func(name string, year model.Year, partOf string) model.Event {
		return model.Event{Aliases: model.Aliases{name}, PointInTime: year, PartOf: model.Link{Note: partOf}, Verses: verses}
	}

	all := &notes.Notes{Events: map[string]model.Event{
		"the-great-flood": event("The Great Flood", -2347, ""),
		"leaving-the-ark": event("Leaving the Ark", -2300, "the-great-flood"),
		"noahs-altar":     event("Noah's Altar", -2300, "leaving-the-ark"),
		"plagues":         event("Plagues", -1491, "exodus"),
		"loop-a":          event("Loop A", -1400, "loop-b"),
		"loop-b":          event("Loop B", -1400, "loop-a"),
		"part-of-loop":    event("Part of Loop", -1400, "loop-a"),
	}}

	assert.Equal(t, DatedList{[]Century{
		{"24th century BC", []ListedEntry{{
			DatedEntry: DatedEntry{"The Great Flood", "/events/the-great-flood/", "2347 BC"},
			Parts: []ListedEntry{{
				DatedEntry: DatedEntry{"Leaving the Ark", "/events/leaving-the-ark/", "2300 BC"},
				Parts:      []ListedEntry{{DatedEntry: DatedEntry{"Noah's Altar", "/events/noahs-altar/", "2300 BC"}}},
			}},
		}}},
		{"15th century BC", []ListedEntry{
			{DatedEntry: DatedEntry{"Plagues", "/events/plagues/", "1491 BC"}},
		}},
		{"14th century BC", []ListedEntry{
			{DatedEntry: DatedEntry{"Loop A", "/events/loop-a/", "1400 BC"}},
			{DatedEntry: DatedEntry{"Loop B", "/events/loop-b/", "1400 BC"}},
			{DatedEntry: DatedEntry{"Part of Loop", "/events/part-of-loop/", "1400 BC"}},
		}},
	}}, NewEvents(all))
}

func TestNewPeriods(t *testing.T) {
	all := &notes.Notes{Periods: map[string]model.Period{
		"lifetime-of-terah": {Aliases: model.Aliases{"Lifetime of Terah"}, StartTime: -2126, EndTime: -1921},
	}}

	assert.Equal(t, DatedList{[]Century{
		{"22nd century BC", []ListedEntry{{DatedEntry: DatedEntry{"Lifetime of Terah", "/periods/lifetime-of-terah/", "2126 BC to 1921 BC"}}}},
	}}, NewPeriods(all), "by the century it starts in")

	assert.Equal(t, DatedList{[]Century{}}, NewPeriods(&notes.Notes{}), "empty, not nil")
}
