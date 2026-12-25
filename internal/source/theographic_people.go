package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

var errNoPerson = errors.New("family link to a person who is not in the file")

// TheographicPerson is one person. Its lists hold other entries' IDs.
type TheographicPerson struct {
	ID     string                  `json:"id"` // "reccdFYIq50NyxNej"
	Fields TheographicPersonFields `json:"fields"`
}

type TheographicPersonFields struct {
	Name                   string          `json:"name"`         // "Abiram"
	DisplayTitle           string          `json:"displayTitle"` // "Abiram (son of Eliab)"
	AlsoCalled             string          `json:"alsoCalled"`   // "Ner,Jehiel"
	Surname                string          `json:"surname"`      // "Iscariot"
	Gender                 string          `json:"gender"`       // "Male"
	BirthYear              TheographicDate `json:"birthYear"`
	DeathYear              TheographicDate `json:"deathYear"`
	BirthPlace             []string        `json:"birthPlace"`
	DeathPlace             []string        `json:"deathPlace"`
	Father                 []string        `json:"father"`
	Mother                 []string        `json:"mother"`
	Partners               []string        `json:"partners"`
	Siblings               []string        `json:"siblings"`
	HalfSiblingsSameFather []string        `json:"halfSiblingsSameFather"`
	HalfSiblingsSameMother []string        `json:"halfSiblingsSameMother"`
	MemberOf               []string        `json:"memberOf"` // groups
	Verses                 []string        `json:"verses"`
}

// ReadTheographicPeople reads theographic-people.json: a list of people.
func ReadTheographicPeople(file []byte) ([]TheographicPerson, error) {
	var people []TheographicPerson
	if err := json.Unmarshal(file, &people); err != nil {
		return nil, fmt.Errorf("theographic-people.json: %w", err)
	}

	if err := theographicPeople(people).check(); err != nil {
		return nil, fmt.Errorf("theographic-people.json: %w", err)
	}

	return people, nil
}

// theographicPeople is every person in the file.
type theographicPeople []TheographicPerson

// check returns the first rule that the people break.
func (p theographicPeople) check() error {
	rules := []func() error{
		p.familyLinksAreToPeople,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// familyLinksAreToPeople checks that every family link leads to a person in the file.
func (p theographicPeople) familyLinksAreToPeople() error {
	ids := make(map[string]bool, len(p))
	for _, person := range p {
		ids[person.ID] = true
	}

	for _, person := range p {
		fields := person.Fields
		family := slices.Concat(fields.Father, fields.Mother, fields.Partners, fields.Siblings,
			fields.HalfSiblingsSameFather, fields.HalfSiblingsSameMother)

		for _, id := range family {
			if !ids[id] {
				return fmt.Errorf("%s: %w: %q", person.ID, errNoPerson, id)
			}
		}
	}

	return nil
}
