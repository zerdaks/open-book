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
	ID     string                  `json:"id"     yaml:"id"` // "reccdFYIq50NyxNej"
	Fields TheographicPersonFields `json:"fields" yaml:"fields"`
}

type TheographicPersonFields struct {
	Name                   string          `json:"name"                   yaml:"name,omitempty"`          // "Abiram"
	DisplayTitle           string          `json:"displayTitle"           yaml:"display_title,omitempty"` // "Abiram (son of Eliab)"
	AlsoCalled             string          `json:"alsoCalled"             yaml:"also_called,omitempty"`   // "Ner,Jehiel"
	Surname                string          `json:"surname"                yaml:"surname,omitempty"`       // "Iscariot"
	Gender                 string          `json:"gender"                 yaml:"gender,omitempty"`        // "Male"
	BirthYear              TheographicDate `json:"birthYear"              yaml:"birth_year,omitempty"`
	DeathYear              TheographicDate `json:"deathYear"              yaml:"death_year,omitempty"`
	BirthPlace             []string        `json:"birthPlace"             yaml:"birth_place,omitempty"`
	DeathPlace             []string        `json:"deathPlace"             yaml:"death_place,omitempty"`
	Father                 []string        `json:"father"                 yaml:"father,omitempty"`
	Mother                 []string        `json:"mother"                 yaml:"mother,omitempty"`
	Partners               []string        `json:"partners"               yaml:"partners,omitempty"`
	Siblings               []string        `json:"siblings"               yaml:"siblings,omitempty"`
	HalfSiblingsSameFather []string        `json:"halfSiblingsSameFather" yaml:"half_siblings_same_father,omitempty"`
	HalfSiblingsSameMother []string        `json:"halfSiblingsSameMother" yaml:"half_siblings_same_mother,omitempty"`
	MemberOf               []string        `json:"memberOf"               yaml:"member_of,omitempty"` // groups
	Verses                 []string        `json:"verses"                 yaml:"-"`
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
