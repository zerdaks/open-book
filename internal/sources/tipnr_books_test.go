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
