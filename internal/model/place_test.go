package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlace(t *testing.T) {
	for _, file := range []string{"place.md", "place-no-site.md"} {
		_, err := LoadNote[Place](readSchemas(t).Place, readTestdata(t, file))
		require.NoError(t, err, file)
	}
}
