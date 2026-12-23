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
	Name    string       `json:"name"` // "20th century BC", or "Undated"
	Entries []DatedEntry `json:"entries"`
}

type DatedEntry struct {
	Name string `json:"name"`
	Href string `json:"href"`           // "/events/birth-of-abraham/"
	When string `json:"when,omitempty"` // "1996 BC"
}

func NewEvents(all *notes.Notes) DatedList {
	list := DatedList{Centuries: []Century{}} // not nil, which JSON writes as null

	for _, link := range all.EventsInOrder() {
		list.add(all.Events[link.Note].Year(), datedEvent(all, link))
	}

	return list
}

func NewPeriods(all *notes.Notes) DatedList {
	list := DatedList{Centuries: []Century{}}

	for _, link := range all.PeriodsInOrder() {
		list.add(all.Periods[link.Note].Year(), datedPeriod(all, link))
	}

	return list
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
func (l *DatedList) add(year model.Year, entry DatedEntry) {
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
