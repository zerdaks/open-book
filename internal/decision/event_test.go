package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEvent(t *testing.T) {
	assert.Equal(t, map[string]Event{
		"Tower of Babel": {
			TheographicID: OneOrMore{"recy4o2BxavybTuX6"},
			Wikidata:      "Q41213",
			Certainty:     "probable",
			Choose:        EventChoice{PointInTime: []string{}},
		},
		"Covenant of the pieces": {
			Wikipedia: "Covenant of the pieces",
			Verses:    OneOrMore{"Gen.15.7-21"},
			Wikidata:  "Q2914214",
		},
		"Giving of the law": {
			Wikipedia: "Giving of the law",
			Verses:    OneOrMore{"Exod.19.1-Exod.24.11", "Deut.5.1"},
			Wikidata:  "Q1",
		},
	}, loadTestdata(t, "event.yaml").Events)
}
