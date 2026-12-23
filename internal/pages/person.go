package pages

import "github.com/zerdaks/open-book/internal/notes"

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
	Certainty    string     `json:"certainty,omitempty"`
	FamilyTree   FamilyTree `json:"family_tree"`
	Events       []Link     `json:"events"`
	Periods      []Link     `json:"periods"`
	Mentions     []Link     `json:"mentions"`
	Sources      []string   `json:"sources"`
}

// NewPerson takes the name of a file in all.People, such as "abraham". The notes
// must have passed Check.
func NewPerson(all *notes.Notes, file string) Person {
	person := all.People[file]

	return Person{
		Name:         person.Aliases.Name(),
		OtherNames:   person.Aliases[1:],
		Born:         person.DateOfBirth.String(),
		Died:         person.DateOfDeath.String(),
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
		FamilyTree:   newFamilyTree(all, file),
		Events:       links(all, all.EventsOf(file), linkToEvent),
		Periods:      links(all, all.PeriodsOf(file), linkToPeriod),
		Mentions:     linksToVerses(all.Mentions(file)),
		Sources:      person.Sources,
	}
}
