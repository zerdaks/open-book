package pages

import (
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// DatedList is what the page that lists the events or periods shows.
type DatedList struct {
	Chronology string    `json:"chronology,omitempty"` // "traditional", or empty if nothing has a date
	Centuries  []Century `json:"centuries"`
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

// NewEvents leaves out events that are part of themselves.
func NewEvents(all *notes.Notes) DatedList {
	list := DatedList{
		Chronology: eventsChronology(all, all.Relations.Events),
		Centuries:  []Century{}, // not nil, which JSON writes as null
	}

	for _, link := range all.Relations.Events {
		event := all.Events[link.Note]
		if _, ok := all.Event(event.PartOf); !ok { // else it is listed inside the bigger event
			list.add(event.Year(), listedEvent(all, link))
		}
	}

	return list
}

func NewPeriods(all *notes.Notes) DatedList {
	list := DatedList{
		Chronology: periodsChronology(all, all.Relations.Periods),
		Centuries:  []Century{},
	}

	for _, link := range all.Relations.Periods {
		list.add(all.Periods[link.Note].Year(), ListedEntry{DatedEntry: datedPeriod(all, link)})
	}

	return list
}

func listedEvent(all *notes.Notes, link model.Link) ListedEntry {
	entry := ListedEntry{DatedEntry: datedEvent(all, link)}

	for _, part := range all.Relations.Notes[link.Note].Parts {
		entry.Parts = append(entry.Parts, listedEvent(all, part))
	}

	return entry
}

func datedEvent(all *notes.Notes, link model.Link) DatedEntry {
	event := all.Events[link.Note]

	return DatedEntry{event.Aliases.Name(), "/events/" + link.Note + "/", event.When()}
}

func datedPeriod(all *notes.Notes, link model.Link) DatedEntry {
	period := all.Periods[link.Note]

	return DatedEntry{period.Aliases.Name(), "/periods/" + link.Note + "/", period.When()}
}

// eventsChronology returns the chronology of the first event that has a date, or "".
func eventsChronology(all *notes.Notes, events []model.Link) string {
	for _, link := range events {
		if event := all.Events[link.Note]; event.Chronology != "" {
			return event.Chronology
		}
	}

	return ""
}

// periodsChronology is eventsChronology for periods.
func periodsChronology(all *notes.Notes, periods []model.Link) string {
	for _, link := range periods {
		if period := all.Periods[link.Note]; period.Chronology != "" {
			return period.Chronology
		}
	}

	return ""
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
