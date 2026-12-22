package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBorder(t *testing.T) {
	_, err := loadNote[Border](readSchemas(t).Border.Head, readTestdata(t, "border.yaml"))
	require.NoError(t, err)
}
