package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlace(t *testing.T) {
	for _, file := range []string{"place.yaml", "place-no-site.yaml"} {
		_, err := loadNote[Place](readSchemas(t).Place.Head, readTestdata(t, file))
		require.NoError(t, err, file)
	}
}
