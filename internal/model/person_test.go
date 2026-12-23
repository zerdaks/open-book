package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPerson(t *testing.T) {
	_, err := LoadNote[Person](readSchemas(t).Person, readTestdata(t, "person.yaml"))
	require.NoError(t, err)
}
