package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroup(t *testing.T) {
	_, err := loadNote[Group](readSchemas(t).Group.Head, readTestdata(t, "group.yaml"))
	require.NoError(t, err)
}
