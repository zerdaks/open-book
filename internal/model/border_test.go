package model

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBorder(t *testing.T) {
	_, err := LoadNote[Border](readSchemas(t).Border, readTestdata(t, "border.md"))
	require.NoError(t, err)
}

func TestBorder_PlaceTwice(t *testing.T) {
	data := bytes.Replace(readTestdata(t, "border.md"), []byte(`"[[sodom]]"`), []byte(`"[[sodom]]", "[[sidon]]"`), 1)

	_, err := LoadNote[Border](readSchemas(t).Border, data)
	require.ErrorContains(t, err, "border_places")
}
