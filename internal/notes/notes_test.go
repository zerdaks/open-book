package notes

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	_, err := Load(os.DirFS("../../vault"))
	require.NoError(t, err)
}

func TestNotes_Person(t *testing.T) {
	notes, err := Load(os.DirFS("../../vault"))
	require.NoError(t, err)

	terah, ok := notes.Person(notes.People["abraham"].Father)
	assert.True(t, ok)
	assert.Equal(t, "Terah (son of Nahor)", terah.Aliases[0])

	_, ok = notes.Person("[[nobody]]")
	assert.False(t, ok)
}
