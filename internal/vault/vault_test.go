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

func TestSlug(t *testing.T) {
	for name, want := range map[string]string{
		"Abraham":                     "abraham",
		"Zechariah (son of Jehoiada)": "zechariah-son-of-jehoiada",
		"Pharaoh (of Abraham's time)": "pharaoh-of-abrahams-time",
		"El-bethel":                   "el-bethel",
		"Café – 2":                    "cafe-2",
		"(?)":                         "",
	} {
		assert.Equal(t, want, Slug(name), name)
	}
}
