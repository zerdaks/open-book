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
		Certainty:     "probable",
		Choose:        PersonChoice{Spouse: []string{}, Father: []string{"Terah (son of Nahor)"}},
	}}, loadTestdata(t, "person.yaml").People)
}
