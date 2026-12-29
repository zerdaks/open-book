package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlace(t *testing.T) {
	assert.Equal(t, map[string]Place{"Babylon": {
		TheographicID:     OneOrMore{"recpqKANUDcRgN4HU", "recO7At5WvGRe0Xsu"},
		TIPNRID:           "Babylon@Gen.10.10-Rev",
		Wikidata:          "Q5684",
		Certainty:         "possible",
		LeaveOut:          []string{"located_in"},
		OpenBible:         "a217d18",
		Site:              "mc9a69d",
		LocatedIn:         "[[shinar]]",
		SaidToBeTheSameAs: []string{"[[shinar]]"},
	}}, loadTestdata(t, "place.yaml").Places)
}
