package decision

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// the schema file loads.
func TestLoadSchema(t *testing.T) {
	_, err := LoadSchema()
	require.NoError(t, err)
}
