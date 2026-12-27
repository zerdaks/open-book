package decision

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
)

func TestEvent(t *testing.T) {
	assert.Equal(t, map[string]Event{
		"Tower of Babel": {
			TheographicID: OneOrMore{"recy4o2BxavybTuX6"},
			Wikidata:      "Q41213",
			Certainty:     "probable",
			PartOf:        "[[primeval-history]]",
			Participant:   []string{"[[noah]]", "[[shem]]"},
			Location:      []string{"[[babylon]]", "[[shinar]]"},
			TimePeriod:    "[[lifetime-of-shem]]",
			Follows:       "[[flood]]",
			Choose:        EventChoice{PointInTime: []string{}},
		},
		"Covenant of the pieces": {
			Wikipedia: "Covenant of the pieces",
			Verses:    []string{"[[genesis-15#^v7|Genesis 15:7–21]]"},
			Wikidata:  "Q2914214",
		},
		"Giving of the law": {
			Wikipedia: "Giving of the law",
			Verses:    []string{"[[exodus-19#^v1|Exodus 19:1–25]]", "[[deuteronomy-5#^v1|Deuteronomy 5:1]]"},
			Wikidata:  "Q1",
		},
	}, loadTestdata(t, "event.yaml").Events)
}

func TestEvent_HasVersesIn(t *testing.T) {
	law := Event{Verses: []string{"[[exodus-19#^v1|Exodus 19:1–25]]", "[[deuteronomy-5#^v1|Deuteronomy 5:1]]"}}

	tests := map[string]bool{
		"exodus-1":      false,
		"exodus-19":     true,
		"exodus-20":     false,
		"deuteronomy-5": true,
	}

	for name, want := range tests {
		chapter, err := bible.ParseChapter(name)
		require.NoError(t, err)
		assert.Equal(t, want, law.HasVersesIn(chapter), name)
	}
}
