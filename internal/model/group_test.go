package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroup(t *testing.T) {
	_, err := LoadNote[Group](readSchemas(t).Group.Head, readTestdata(t, "group.yaml"))
	require.NoError(t, err)
}
