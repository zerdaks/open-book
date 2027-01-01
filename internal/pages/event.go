package pages

import (
	"cmp"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// Event is what an event's page shows.
type Event struct {
	Name         string       `json:"name"`
	OtherNames   []string     `json:"other_names"`
	When         string       `json:"when,omitempty"` // "1921 BC"
	Chronology   string       `json:"chronology,omitempty"`
	Participants []Link       `json:"participants"`
	Locations    []Link       `json:"locations"`
	Period       *Link        `json:"period,omitempty"`
	PartOf       *Link        `json:"part_of,omitempty"`
	Parts        []Link       `json:"parts"`
	Follows      *Link        `json:"follows,omitempty"`
	FollowedBy   []Link       `json:"followed_by"`
	Verses       []Link       `json:"verses"`
	Before       []DatedEntry `json:"before"`             // up to three
	After        []DatedEntry `json:"after"`              // up to three
	DatedBy      string       `json:"dated_by,omitempty"` // the timeline's chronology, such as "traditional"
	Wikidata     string       `json:"wikidata,omitempty"`
	Sources      []string     `json:"sources"`
}

// NewEvent takes the name of an event's file, such as "tower-of-babel", which
// must be in all.Events.
func NewEvent(all *notes.Notes, file string) Event {
	event := all.Events[file]
	before, after := around(all.Relations.Events, file)

	return Event{
		Name:         event.Aliases.Name(),
		OtherNames:   event.Aliases.OtherNames(),
		When:         event.When(),
		Chronology:   event.Chronology,
		Participants: links(all, event.Participant, linkToParticipant),
		Locations:    links(all, event.Location, linkToPlace),
		Period:       maybeLink(all, event.TimePeriod, linkToPeriod),
		PartOf:       maybeLink(all, event.PartOf, linkToEvent),
		Parts:        links(all, all.Relations.Notes[file].Parts, linkToEvent),
		Follows:      maybeLink(all, event.Follows, linkToEvent),
		FollowedBy:   links(all, all.Relations.Notes[file].FollowedBy, linkToEvent),
		Verses:       links(all, event.Verses, linkToVerse),
		Before:       datedEvents(all, before),
		After:        datedEvents(all, after),
		DatedBy:      cmp.Or(event.Chronology, eventsChronology(all, before), eventsChronology(all, after)),
		Wikidata:     event.Wikidata,
		Sources:      event.Sources,
	}
}

func datedEvents(all *notes.Notes, events []model.Link) []DatedEntry {
	entries := make([]DatedEntry, 0, len(events)) // not nil

	for _, link := range events {
		entries = append(entries, datedEvent(all, link))
	}

	return entries
}

// around returns the three links before the file's own, and the three after. There are none
// if the file isn't in the order, as when docs/relations.json is missing.
func around(order []model.Link, file string) ([]model.Link, []model.Link) {
	for at, link := range order {
		if link.Note == file {
			return lastThree(order[:at]), firstThree(order[at+1:])
		}
	}

	return nil, nil
}

// firstThree returns them all if there are fewer.
func firstThree(links []model.Link) []model.Link {
	if len(links) <= 3 {
		return links
	}

	return links[:3]
}

// lastThree returns them all if there are fewer.
func lastThree(links []model.Link) []model.Link {
	if len(links) <= 3 {
		return links
	}

	return links[len(links)-3:]
}
