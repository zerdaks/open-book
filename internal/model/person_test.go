package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPerson(t *testing.T) {
	_, err := loadNote[Person](readSchemas(t).Person.Head, readTestdata(t, "person.yaml"))
	require.NoError(t, err)
}
