package source

import (
	"encoding/json"
	"fmt"
)

// TheographicPerson is one person in Theographic. The lists hold the IDs of its
// other entries, such as "recgQtoCtBjbsPwAw".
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

	return people, nil
}
