package vault

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// a verse's block ID is ^v followed by its number.
func TestVerseBlockID(t *testing.T) {
	assert.Equal(t, "^v1", VerseBlockID(1))
	assert.Equal(t, "^v12", VerseBlockID(12))
	assert.Equal(t, "^v176", VerseBlockID(176))
}
