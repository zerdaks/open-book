package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPeriod(t *testing.T) {
	assert.Equal(t, map[string]Period{"Lifetime of Abraham": {
		TheographicID: OneOrMore{"recfnatCOLEHFYeLB"},
		Wikidata:      "Q2",
		Participant:   []string{"[[abraham|Abraham]]", "[[sarah|Sarah]]"},
		Follows:       "[[lifetime-of-terah|Lifetime of Terah]]",
		LeaveOut:      []string{"follows"},
	}}, loadTestdata(t, "period.yaml").Periods)
}
