package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLink(t *testing.T) {
	tests := map[string]Link{
		"[[terah]]":                       {Note: "terah"},
		"[[terah|Terah]]":                 {Note: "terah", Text: "Terah"},
		"[[genesis-12#^v1|Genesis 12:1]]": {Note: "genesis-12", Verse: "v1", Text: "Genesis 12:1"},
		"![[terah]]":                      {Note: "terah", Embed: true},
	}

	for text, want := range tests {
		var link Link
		require.NoError(t, link.UnmarshalText([]byte(text)))
		assert.Equal(t, want, link)

		written, err := link.MarshalText()
		require.NoError(t, err)
		assert.Equal(t, text, string(written))
	}

	for _, text := range []string{"", "terah", "[[terah"} {
		require.ErrorIs(t, new(Link).UnmarshalText([]byte(text)), errLink, text)
	}
}
