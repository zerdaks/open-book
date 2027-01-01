package pages

import (
	"cmp"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// Period is what a period's page shows.
type Period struct {
	Name         string       `json:"name"`
	OtherNames   []string     `json:"other_names"`
	When         string       `json:"when,omitempty"` // "2126 BC to 1921 BC"
	Chronology   string       `json:"chronology,omitempty"`
	Participants []Link       `json:"participants"`
	Follows      *Link        `json:"follows,omitempty"`
	FollowedBy   []Link       `json:"followed_by"`
	Events       []Link       `json:"events"`
	Before       []DatedEntry `json:"before"`             // up to three
	After        []DatedEntry `json:"after"`              // up to three
	DatedBy      string       `json:"dated_by,omitempty"` // the timeline's chronology, such as "traditional"
	Wikidata     string       `json:"wikidata,omitempty"`
	Sources      []string     `json:"sources"`
}

// NewPeriod takes the name of a period's file, such as "lifetime-of-terah",
// which must be in all.Periods.
func NewPeriod(all *notes.Notes, file string) Period {
	period := all.Periods[file]
	before, after := around(all.Relations.Periods, file)

	return Period{
		Name:         period.Aliases.Name(),
		OtherNames:   period.Aliases.OtherNames(),
		When:         period.When(),
		Chronology:   period.Chronology,
		Participants: links(all, period.Participant, linkToParticipant),
		Follows:      maybeLink(all, period.Follows, linkToPeriod),
		FollowedBy:   links(all, all.Relations.Notes[file].FollowedBy, linkToPeriod),
		Events:       links(all, all.Relations.Notes[file].Events, linkToEvent),
		Before:       datedPeriods(all, before),
		After:        datedPeriods(all, after),
		DatedBy:      cmp.Or(period.Chronology, periodsChronology(all, before), periodsChronology(all, after)),
		Wikidata:     period.Wikidata,
		Sources:      period.Sources,
	}
}

func datedPeriods(all *notes.Notes, periods []model.Link) []DatedEntry {
	entries := make([]DatedEntry, 0, len(periods)) // not nil

	for _, link := range periods {
		entries = append(entries, datedPeriod(all, link))
	}

	return entries
}
