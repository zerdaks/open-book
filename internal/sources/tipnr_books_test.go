package sources

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/bible"
)

func TestTIPNRBooks(t *testing.T) {
	codes := make([]string, 0, len(bible.Books))
	for _, book := range bible.Books {
		codes = append(codes, book.Code)
	}

	assert.ElementsMatch(t, codes, slices.Collect(maps.Values(tipnrBooks)))
}

func TestTIPNRVerse(t *testing.T) {
	tests := map[string][2]string{
		"Exo.7.10":    {"Exod.7.10", ""},
		"Exo.7.10b":   {"Exod.7.10", "b"},
		"LXX.Est.3.1": {".Est.3.1", ""}, // no verse of the Bible text
	}

	for verse, want := range tests {
		id, occurrence := TIPNRVerse(verse)
		assert.Equal(t, want, [2]string{id, occurrence}, verse)
	}
}
