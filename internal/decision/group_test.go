package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGroup(t *testing.T) {
	assert.Equal(t, map[string]Group{"Levites": {
		TheographicID: OneOrMore{"recH5aFqTzpwfDSRi"},
		TIPNRID:       "Tribe of Levi",
		Wikidata:      "Q48175",
		Certainty:     "probable",
		Choose:        GroupChoice{PartOf: []string{}},
	}}, loadTestdata(t, "group.yaml").Groups)
}
