package pages

import "github.com/zerdaks/open-book/internal/notes"

// Group is what a group's page shows.
type Group struct {
	Name       string   `json:"name"`
	OtherNames []string `json:"other_names"`
	Members    []Link   `json:"members"`
	PartOf     *Link    `json:"part_of,omitempty"`
	Subgroups  []Link   `json:"subgroups"`
	Certainty  string   `json:"certainty,omitempty"`
	Events     []Link   `json:"events"`
	Periods    []Link   `json:"periods"`
	Mentions   []Link   `json:"mentions"`
	Sources    []string `json:"sources"`
}

// NewGroup takes the name of a group's file, such as "hebrews", which must be
// in all.Groups.
func NewGroup(all *notes.Notes, file string) Group {
	group := all.Groups[file]

	return Group{
		Name:       group.Aliases.Name(),
		OtherNames: group.Aliases[1:],
		Members:    links(all, all.Members(file), linkToPerson),
		PartOf:     maybeLink(all, group.PartOf, linkToGroup),
		Subgroups:  links(all, all.Subgroups(file), linkToGroup),
		Certainty:  group.Certainty,
		Events:     links(all, all.EventsOf(file), linkToEvent),
		Periods:    links(all, all.PeriodsOf(file), linkToPeriod),
		Mentions:   linksToVerses(all.Mentions(file)),
		Sources:    group.Sources,
	}
}
