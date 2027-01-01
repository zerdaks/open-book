package pages

import (
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// Person is what a person's page shows.
type Person struct {
	Name         string     `json:"name"`
	OtherNames   []string   `json:"other_names"`
	Born         string     `json:"born,omitempty"` // "2126 BC"
	Died         string     `json:"died,omitempty"`
	Chronology   string     `json:"chronology,omitempty"`
	Father       *Link      `json:"father,omitempty"`
	Mother       *Link      `json:"mother,omitempty"`
	Spouses      []Link     `json:"spouses"`
	Siblings     []Link     `json:"siblings"`
	Children     []Link     `json:"children"`
	PlaceOfBirth *Link      `json:"place_of_birth,omitempty"`
	PlaceOfDeath *Link      `json:"place_of_death,omitempty"`
	MemberOf     []Link     `json:"member_of"`
	FamilyTree   FamilyTree `json:"family_tree"`
	Events       []Link     `json:"events"`
	Periods      []Link     `json:"periods"`
	Mentions     []Mention  `json:"mentions"`
	Wikidata     string     `json:"wikidata,omitempty"`
	Sources      []string   `json:"sources"`
}

// NewPerson takes the name of a file in all.People, such as "abraham".
func NewPerson(all *notes.Notes, file string) Person {
	person := all.People[file]

	return Person{
		Name:         person.Aliases.Name(),
		OtherNames:   person.Aliases.OtherNames(),
		Born:         person.DateOfBirth.String(),
		Died:         person.DateOfDeath.String(),
		Chronology:   person.Chronology,
		Father:       maybePersonLink(all, person, person.Father, linkToPerson),
		Mother:       maybePersonLink(all, person, person.Mother, linkToPerson),
		Spouses:      personLinks(all, person, person.Spouse, linkToPerson),
		Siblings:     personLinks(all, person, all.Relations.Notes[file].Siblings, linkToPerson),
		Children:     childLinks(all, file),
		PlaceOfBirth: maybePersonLink(all, person, person.PlaceOfBirth, linkToPlace),
		PlaceOfDeath: maybePersonLink(all, person, person.PlaceOfDeath, linkToPlace),
		MemberOf:     personLinks(all, person, person.MemberOf, linkToGroup),
		FamilyTree:   newFamilyTree(all, file),
		Events:       links(all, all.Relations.Notes[file].Events, linkToEvent),
		Periods:      links(all, all.Relations.Notes[file].Periods, linkToPeriod),
		Mentions:     newMentions(all, file),
		Wikidata:     person.Wikidata,
		Sources:      person.Sources,
	}
}

// maybePersonLink is maybeLink for one of the person's own links, which may be uncertain.
func maybePersonLink(all *notes.Notes, person model.Person, link model.Link, to linkTo) *Link {
	made := maybeLink(all, link, to)
	if made != nil {
		made.Uncertain = person.IsUncertain(link)
	}

	return made
}

// personLinks is links for the person's own links, which may be uncertain.
func personLinks(all *notes.Notes, person model.Person, list []model.Link, to linkTo) []Link {
	made := links(all, list, to)
	for i, link := range list {
		made[i].Uncertain = person.IsUncertain(link)
	}

	return made
}

func childLinks(all *notes.Notes, parent string) []Link {
	children := all.Relations.Notes[parent].Children
	made := make([]Link, 0, len(children)) // not nil

	for _, child := range children {
		made = append(made, linkToChild(all, parent, child))
	}

	return made
}

// linkToChild is uncertain if the child's note says the parent is.
func linkToChild(all *notes.Notes, parent string, child model.Link) Link {
	made := linkToPerson(all, child)
	made.Uncertain = all.People[child.Note].IsUncertain(model.Link{Note: parent})

	return made
}
