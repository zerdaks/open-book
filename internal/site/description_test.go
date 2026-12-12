package site

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

// a description is cut after a whole word, and left alone if it fits.
func TestShorten(t *testing.T) {
	assert.Equal(t, "one two", shorten("one\ntwo", 7))
	assert.Equal(t, "one two…", shorten("one two, three", 10))
	assert.Equal(t, 5, utf8.RuneCountInString(shorten("“one two", 5)))
}
