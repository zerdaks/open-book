package pages

import (
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// Person is what a person's page shows.
type Person struct {
	Name         string     `json:"name"`
	OtherNames   []string   `json:"otherNames"`
	Born         model.Year `json:"born,omitempty"` // -2126 is 2126 BC
	Died         model.Year `json:"died,omitempty"`
	Chronology   string     `json:"chronology,omitempty"`
	Father       *Link      `json:"father,omitempty"`
	Mother       *Link      `json:"mother,omitempty"`
	Spouses      []Link     `json:"spouses"`
	Siblings     []Link     `json:"siblings"`
	Children     []Link     `json:"children"`
	PlaceOfBirth *Link      `json:"placeOfBirth,omitempty"`
	PlaceOfDeath *Link      `json:"placeOfDeath,omitempty"`
	MemberOf     []Link     `json:"memberOf"`
	Certainty    string     `json:"certainty,omitempty"`
	Mentions     []Link     `json:"mentions"`
	Sources      []string   `json:"sources"`
}

// NewPerson takes the name of a person's file, such as "abraham", which must
// be in all.People.
func NewPerson(all *notes.Notes, file string) Person {
	person := all.People[file]

	return Person{
		Name:         person.Aliases.Name(),
		OtherNames:   person.Aliases[1:],
		Born:         person.DateOfBirth,
		Died:         person.DateOfDeath,
		Chronology:   person.Chronology,
		Father:       maybeLink(all, person.Father, linkToPerson),
		Mother:       maybeLink(all, person.Mother, linkToPerson),
		Spouses:      links(all, person.Spouse, linkToPerson),
		Siblings:     links(all, all.Siblings(file), linkToPerson),
		Children:     links(all, all.Children(file), linkToPerson),
		PlaceOfBirth: maybeLink(all, person.PlaceOfBirth, linkToPlace),
		PlaceOfDeath: maybeLink(all, person.PlaceOfDeath, linkToPlace),
		MemberOf:     links(all, person.MemberOf, linkToGroup),
		Certainty:    person.Certainty,
		Mentions:     linksToVerses(all.Mentions(file)),
		Sources:      person.Sources,
	}
}
