package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPeriod(t *testing.T) {
	assert.Equal(t, map[string]Period{"Lifetime of Abraham": {
		TheographicID: OneOrMore{"recfnatCOLEHFYeLB"},
		Wikidata:      "Q2",
		Certainty:     "probable",
		Choose:        PeriodChoice{Follows: []string{}},
	}}, loadTestdata(t, "period.yaml").Periods)
}
