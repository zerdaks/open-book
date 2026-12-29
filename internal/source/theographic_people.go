package source

import (
	"encoding/json"
	"fmt"
)

// TheographicPerson is one person. Its lists hold other entries' IDs.
type TheographicPerson struct {
	ID     string                  `json:"id"     yaml:"id"` // "reccdFYIq50NyxNej"
	Fields TheographicPersonFields `json:"fields" yaml:"fields"`
}

type TheographicPersonFields struct {
	Name                   string           `json:"name"                   yaml:"name,omitempty"`          // "Abiram"
	DisplayTitle           string           `json:"displayTitle"           yaml:"display_title,omitempty"` // "Abiram (son of Eliab)"
	AlsoCalled             TheographicNames `json:"alsoCalled"             yaml:"also_called,omitempty"`   // "Ner", "Jehiel"
	Surname                string           `json:"surname"                yaml:"surname,omitempty"`       // "Iscariot"
	Gender                 string           `json:"gender"                 yaml:"gender,omitempty"`        // "Male"
	BirthYear              TheographicDate  `json:"birthYear"              yaml:"birth_year,omitempty"`
	DeathYear              TheographicDate  `json:"deathYear"              yaml:"death_year,omitempty"`
	DateOfBirth            int              `json:"-"                      yaml:"date_of_birth,omitempty"` // worked out from BirthYear
	DateOfDeath            int              `json:"-"                      yaml:"date_of_death,omitempty"` // worked out from DeathYear
	BirthPlace             []string         `json:"birthPlace"             yaml:"birth_place,omitempty"`
	DeathPlace             []string         `json:"deathPlace"             yaml:"death_place,omitempty"`
	Father                 []string         `json:"father"                 yaml:"father,omitempty"`
	Mother                 []string         `json:"mother"                 yaml:"mother,omitempty"`
	Partners               []string         `json:"partners"               yaml:"partners,omitempty"`
	Siblings               []string         `json:"siblings"               yaml:"siblings,omitempty"`
	HalfSiblingsSameFather []string         `json:"halfSiblingsSameFather" yaml:"half_siblings_same_father,omitempty"`
	HalfSiblingsSameMother []string         `json:"halfSiblingsSameMother" yaml:"half_siblings_same_mother,omitempty"`
	MemberOf               []string         `json:"memberOf"               yaml:"member_of,omitempty"` // groups
	Verses                 []string         `json:"verses"                 yaml:"-"`
	VerseCount             int              `json:"-"                      yaml:"verse_count,omitempty"` // worked out from Verses
}

// ReadTheographicPeople reads theographic-people.json: a list of people.
func ReadTheographicPeople(file []byte) ([]TheographicPerson, error) {
	var people []TheographicPerson
	if err := json.Unmarshal(file, &people); err != nil {
		return nil, fmt.Errorf("theographic-people.json: %w", err)
	}

	for i, person := range people {
		born, err := person.Fields.BirthYear.Year()
		if err != nil {
			return nil, fmt.Errorf("theographic-people.json: %s: %w", person.ID, err)
		}

		died, err := person.Fields.DeathYear.Year()
		if err != nil {
			return nil, fmt.Errorf("theographic-people.json: %s: %w", person.ID, err)
		}

		people[i].Fields.DateOfBirth = born
		people[i].Fields.DateOfDeath = died
		people[i].Fields.VerseCount = len(person.Fields.Verses)
	}

	return people, nil
}
