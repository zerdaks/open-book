package legacywrite

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/library"
)

func ref(t *testing.T, osis string) library.Ref {
	t.Helper()

	r, err := library.ParseOSIS(osis)
	require.NoError(t, err)

	return r
}

func TestVerseLink(t *testing.T) {
	for _, test := range []struct{ from, to, want string }{
		{"Heb.11.8", "Heb.11.8", "[[hebrews-11#^v8|Hebrews 11:8]]"},
		{"Acts.7.2", "Acts.7.6", "[[acts-7#^v2|Acts 7:2–6]]"},
		{"Gen.11.31", "Gen.12.3", "[[genesis-11#^v31|Genesis 11:31–12:3]]"},
		{"Gen.50.26", "Exod.1.1", "[[genesis-50#^v26|Genesis 50:26–Exodus 1:1]]"},
		{"Song.1.14", "Song.1.14", "[[song-of-solomon-1#^v14|Song of Solomon 1:14]]"},
	} {
		assert.Equal(t, test.want, verseLink(ref(t, test.from), ref(t, test.to)))
	}
}

// each run of consecutive verses is one link, in canonical order.
func TestPassages(t *testing.T) {
	refs := []library.Ref{
		ref(t, "Exod.1.1"), ref(t, "Gen.12.2"), ref(t, "Gen.12.1"), ref(t, "Gen.12.1"), ref(t, "Gen.12.4"), ref(t, "Gen.11.32"),
	}

	assert.Equal(t, []string{
		"[[genesis-11#^v32|Genesis 11:32]]",
		"[[genesis-12#^v1|Genesis 12:1–2]]",
		"[[genesis-12#^v4|Genesis 12:4]]",
		"[[exodus-1#^v1|Exodus 1:1]]",
	}, passages(refs))
}

// Theographic counts a year 0; the conventions do not.
func TestYears(t *testing.T) {
	for date, want := range map[string]int{"-4003": -4004, "-3": -4, "0": -1, "9": 9, "0030-05-01": 30} {
		year, ok := parseYear(date)
		assert.True(t, ok, date)
		assert.Equal(t, want, historical(year), date)
	}

	_, ok := parseYear("c. 30")
	assert.False(t, ok)
}

func TestWholeYears(t *testing.T) {
	for s, want := range map[string]int{"": 0, "1D": 0, "40D": 0, "3M10D": 0, "1W": 0, "1Y": 1, "7Y6M": 7, "2.5Y": 2, "18M": 1} {
		years, ok := wholeYears(s)
		assert.True(t, ok, s)
		assert.Equal(t, want, years, s)
	}

	_, ok := wholeYears("long")
	assert.False(t, ok)
}
