package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBorder(t *testing.T) {
	_, err := LoadNote[Border](readSchemas(t).Border, readTestdata(t, "border.md"))
	require.NoError(t, err)
}
