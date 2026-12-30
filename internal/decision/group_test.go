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
		PartOf:        "[[nation-of-israel|Nation of Israel]]",
		LeaveOut:      []string{"part_of"},
	}}, loadTestdata(t, "group.yaml").Groups)
}
