package decisions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewFileName(t *testing.T) {
	tests := map[string]string{
		"Abraham":                   "abraham",
		"Haran (city)":              "haran-city",
		"Paddan-aram":               "paddan-aram",
		"Jacob’s well":              "jacobs-well",
		"Jacob's well":              "jacobs-well",
		"Exile – Return":            "exile-return",
		"Pharaoh (time of Abraham)": "pharaoh-time-of-abraham",
		"(?)":                       "",
	}

	for name, want := range tests {
		assert.Equal(t, want, newFileName(name), name)
	}
}
