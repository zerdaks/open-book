package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// every schema file loads.
func TestLoadSchemas(t *testing.T) {
	_, err := LoadSchemas(SchemaFiles)
	require.NoError(t, err)
}
