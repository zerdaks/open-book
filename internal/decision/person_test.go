package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPerson(t *testing.T) {
	assert.Equal(t, map[string]Person{"Abraham": {
		TheographicID: OneOrMore{"reccdFYIq50NyxNej"},
		TIPNRID:       "Abraham@Gen.11.26-1Pe",
		Wikidata:      "Q9181",
		Father:        "[[terah-son-of-nahor|Terah (son of Nahor)]]",
		Mother:        "[[amathlaah|Amathlaah]]",
		Spouse:        []string{"[[hagar|Hagar]]", "[[sarah|Sarah]]"},
		Sibling:       []string{"[[haran-son-of-terah|Haran (son of Terah)]]", "[[sarah|Sarah]]"},
		PlaceOfBirth:  "[[ur-city|Ur (city)]]",
		PlaceOfDeath:  "[[hebron|Hebron]]",
		MemberOf:      []string{"[[hebrews|Hebrews]]"},
		Uncertain:     []string{"[[amathlaah|Amathlaah]]"},
		LeaveOut:      []string{"father", "spouse"},
	}}, loadTestdata(t, "person.yaml").People)
}
