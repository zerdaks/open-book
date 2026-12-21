package vault

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the schemas load, with what each type stores, the dates and the inverses in
// file order.
func TestLoadSchema(t *testing.T) {
	s, err := loadSchema()
	require.NoError(t, err)

	assert.True(t, Stores("person", "father"))
	assert.False(t, Stores("place", "father"))
	assert.False(t, Stores("chapter", "instance_of"))
	assert.True(t, IsDate("start_time"))
	assert.False(t, IsDate("father"))
	assert.Equal(t, "father and mother", s.inverses["children"])
	assert.Equal(t, "participant and location", s.inverses["events"])
	assert.Equal(t, `a link, such as "[[terah]]"`, s.types[person].properties["father"])
	assert.Equal(t, "a whole number from 0 to 1000", s.types[place].properties["coordinate_confidence"])
}
