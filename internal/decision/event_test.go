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

func TestEvent_Verses(t *testing.T) {
	load := func(verses string) error {
		_, err := Load(readSchema(t), []byte("events: {Flood: {wikipedia: Flood, wikidata: Q1, verses: "+verses+"}}"))

		return err
	}

	for _, verses := range []string{
		"Gen.15.7", "Gen.15.7-7", "Gen.15.7-21", "Gen.15.7-16.3", "Gen.9.20-10.1", "Exod.19.1-Exod.24.11",
	} {
		require.NoError(t, load(verses), verses)
	}

	for _, verses := range []string{"Gen.50.1-Exod.1.1", "[Gen.6.1, Gen.50.1-Exod.50.2]"} {
		require.ErrorIs(t, load(verses), errTwoBooks, verses)
	}

	for _, verses := range []string{"Gen.15.21-7", "Gen.16.3-15.7", "Exod.24.11-Exod.19.20", "[Gen.6.1, Gen.15.21-7]"} {
		require.ErrorIs(t, load(verses), errBackwards, verses)
	}

	for _, verses := range []string{"Gen.99.7-21", "Gen.50.1-51.2", "Gne.15.7", "[Gen.6.1, Gen.51.1]"} {
		require.ErrorIs(t, load(verses), errNoChapter, verses)
	}
}

func TestEvent_HasVersesIn(t *testing.T) {
	law := Event{Verses: OneOrMore{"Exod.19.1-Exod.24.11", "Deut.5.1"}}

	tests := map[string]bool{
		"exodus-18":     false,
		"exodus-19":     true,
		"exodus-20":     true, // between the first and the last
		"exodus-24":     true,
		"exodus-25":     false,
		"deuteronomy-5": true,
		"genesis-20":    false,
	}

	for name, want := range tests {
		chapter, err := bible.ParseChapter(name)
		require.NoError(t, err)

		got, err := law.HasVersesIn(chapter)
		require.NoError(t, err)
		assert.Equal(t, want, got, name)
	}
}

func TestEvent_FirstAndLastVerses(t *testing.T) {
	verses, err := Event{Verses: OneOrMore{"Exod.19.1-24.11", "Deut.5.1"}}.FirstAndLastVerses()
	require.NoError(t, err)
	assert.Equal(t, []string{"Exod.19.1", "Exod.24.11", "Deut.5.1", "Deut.5.1"}, verses)
}
