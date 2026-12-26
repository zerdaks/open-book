package pages

import (
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// DatedList is what the page that lists the events or periods shows.
type DatedList struct {
	Centuries []Century `json:"centuries"`
}

type Century struct {
	Name    string        `json:"name"` // "20th century BC", or "Undated"
	Entries []ListedEntry `json:"entries"`
}

type ListedEntry struct {
	DatedEntry

	Parts []ListedEntry `json:"parts,omitempty"` // events that are part of this one, whatever their century
}

type DatedEntry struct {
	Name string `json:"name"`
	Href string `json:"href"`           // "/events/birth-of-abraham/"
	When string `json:"when,omitempty"` // "1996 BC"
}

func NewEvents(all *notes.Notes) DatedList {
	list := DatedList{Centuries: []Century{}} // not nil, which JSON writes as null

	for _, link := range all.EventsInOrder() {
		if !insideBiggerEvent(all, link.Note) {
			list.add(all.Events[link.Note].Year(), listedEvent(all, link))
		}
	}

	return list
}

func NewPeriods(all *notes.Notes) DatedList {
	list := DatedList{Centuries: []Century{}}

	for _, link := range all.PeriodsInOrder() {
		list.add(all.Periods[link.Note].Year(), ListedEntry{DatedEntry: datedPeriod(all, link)})
	}

	return list
}

func listedEvent(all *notes.Notes, link model.Link) ListedEntry {
	entry := ListedEntry{DatedEntry: datedEvent(all, link)}

	for _, part := range all.PartsOf(link.Note) {
		if insideBiggerEvent(all, part.Note) {
			entry.Parts = append(entry.Parts, listedEvent(all, part))
		}
	}

	return entry
}

// insideBiggerEvent returns false if the bigger event has no note yet, or if
// the events are part of each other in a loop, which would list none of them.
func insideBiggerEvent(all *notes.Notes, file string) bool {
	bigger, ok := all.Event(all.Events[file].PartOf)
	if !ok {
		return false
	}

	seen := map[string]bool{file: true, all.Events[file].PartOf.Note: true}

	for {
		next := bigger.PartOf
		if bigger, ok = all.Event(next); !ok {
			return true
		}

		if seen[next.Note] {
			return false
		}

		seen[next.Note] = true
	}
}

func datedEvent(all *notes.Notes, link model.Link) DatedEntry {
	event := all.Events[link.Note]

	return DatedEntry{event.Aliases.Name(), "/events/" + link.Note + "/", event.When()}
}

func datedPeriod(all *notes.Notes, link model.Link) DatedEntry {
	period := all.Periods[link.Note]

	return DatedEntry{period.Aliases.Name(), "/periods/" + link.Note + "/", period.When()}
}

// add needs the entries in order. It starts a new century when the year is not
// in the last one.
func (l *DatedList) add(year model.Year, entry ListedEntry) {
	name := year.Century()
	if year == 0 {
		name = "Undated"
	}

	last := len(l.Centuries) - 1
	if last < 0 || l.Centuries[last].Name != name {
		l.Centuries = append(l.Centuries, Century{Name: name})
		last++
	}

	l.Centuries[last].Entries = append(l.Centuries[last].Entries, entry)
}
