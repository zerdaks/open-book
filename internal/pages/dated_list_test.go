package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/relations"
)

func TestNewEvents(t *testing.T) {
	verses := []model.Link{{Note: "genesis-11", Verse: "v1"}}
	all := &notes.Notes{Events: map[string]model.Event{
		"birth-of-abraham": {Aliases: model.Aliases{"Birth of Abraham"}, PointInTime: -1996, Verses: verses},
		"creation":         {Aliases: model.Aliases{"Creation"}, Verses: verses},
		"death-of-reu":     {Aliases: model.Aliases{"Death of Reu"}, PointInTime: -1978, Chronology: "traditional", Verses: verses},
		"death-of-salah":   {Aliases: model.Aliases{"Death of Salah"}, PointInTime: -1878, Verses: verses},
	}, Relations: relations.Relations{
		Events: []model.Link{{Note: "birth-of-abraham"}, {Note: "death-of-reu"}, {Note: "death-of-salah"}, {Note: "creation"}},
	}}

	assert.Equal(t, DatedList{"traditional", []Century{
		{"20th century BC", []ListedEntry{
			{DatedEntry: DatedEntry{"Birth of Abraham", "/events/birth-of-abraham/", "1996 BC"}},
			{DatedEntry: DatedEntry{"Death of Reu", "/events/death-of-reu/", "1978 BC"}},
		}},
		{"19th century BC", []ListedEntry{{DatedEntry: DatedEntry{"Death of Salah", "/events/death-of-salah/", "1878 BC"}}}},
		{"Undated", []ListedEntry{{DatedEntry: DatedEntry{"Creation", "/events/creation/", ""}}}},
	}}, NewEvents(all))

	assert.Equal(t, DatedList{"", []Century{}}, NewEvents(&notes.Notes{}), "empty, not nil")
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
	}, Relations: relations.Relations{
		Notes: map[string]relations.Note{
			"the-great-flood": {Parts: []model.Link{{Note: "leaving-the-ark"}}},
			"leaving-the-ark": {Parts: []model.Link{{Note: "noahs-altar"}}},
			"exodus":          {Parts: []model.Link{{Note: "plagues"}}},
		},
		Events: []model.Link{{Note: "the-great-flood"}, {Note: "leaving-the-ark"}, {Note: "noahs-altar"}, {Note: "plagues"}},
	}}

	assert.Equal(t, DatedList{"", []Century{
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
	}}, NewEvents(all))
}

func TestNewPeriods(t *testing.T) {
	all := &notes.Notes{Periods: map[string]model.Period{
		"lifetime-of-terah": {Aliases: model.Aliases{"Lifetime of Terah"}, StartTime: -2126, EndTime: -1921, Chronology: "traditional"},
	}, Relations: relations.Relations{Periods: []model.Link{{Note: "lifetime-of-terah"}}}}

	assert.Equal(t, DatedList{"traditional", []Century{
		{"22nd century BC", []ListedEntry{{DatedEntry: DatedEntry{"Lifetime of Terah", "/periods/lifetime-of-terah/", "2126 BC to 1921 BC"}}}},
	}}, NewPeriods(all), "by the century it starts in")

	assert.Equal(t, DatedList{"", []Century{}}, NewPeriods(&notes.Notes{}), "empty, not nil")
}

func TestDatedBy_Neighbours(t *testing.T) {
	all := &notes.Notes{
		Events: map[string]model.Event{
			"creation": {Aliases: model.Aliases{"Creation"}},
			"exodus":   {Aliases: model.Aliases{"Exodus"}, PointInTime: -1491, Chronology: "traditional"},
		},
		Periods: map[string]model.Period{
			"exile":   {Aliases: model.Aliases{"Exile"}},
			"sojourn": {Aliases: model.Aliases{"Sojourn"}, StartTime: -1921, EndTime: -1491, Chronology: "traditional"},
		},
		Relations: relations.Relations{
			Events:  []model.Link{{Note: "exodus"}, {Note: "creation"}},
			Periods: []model.Link{{Note: "sojourn"}, {Note: "exile"}},
		},
	}

	assert.Equal(t, "traditional", NewEvent(all, "creation").DatedBy, "from the event before it")
	assert.Equal(t, "traditional", NewPeriod(all, "exile").DatedBy, "from the period before it")
}
