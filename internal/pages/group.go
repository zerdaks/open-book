package pages

import "github.com/zerdaks/open-book/internal/notes"

// Group is what a group's page shows.
type Group struct {
	Name       string    `json:"name"`
	OtherNames []string  `json:"other_names"`
	Members    []Link    `json:"members"`
	PartOf     *Link     `json:"part_of,omitempty"`
	Subgroups  []Link    `json:"subgroups"`
	Events     []Link    `json:"events"`
	Periods    []Link    `json:"periods"`
	Mentions   []Mention `json:"mentions"`
	Wikidata   string    `json:"wikidata,omitempty"`
	Sources    []string  `json:"sources"`
}

// NewGroup takes the name of a group's file, such as "hebrews", which must be
// in all.Groups.
func NewGroup(all *notes.Notes, file string) Group {
	group := all.Groups[file]

	return Group{
		Name:       group.Aliases.Name(),
		OtherNames: group.Aliases.OtherNames(),
		Members:    links(all, all.Relations.Notes[file].Members, linkToPerson),
		PartOf:     maybeLink(all, group.PartOf, linkToGroup),
		Subgroups:  links(all, all.Relations.Notes[file].Subgroups, linkToGroup),
		Events:     links(all, all.Relations.Notes[file].Events, linkToEvent),
		Periods:    links(all, all.Relations.Notes[file].Periods, linkToPeriod),
		Mentions:   newMentions(all, file),
		Wikidata:   group.Wikidata,
		Sources:    group.Sources,
	}
}
