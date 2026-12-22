package vault

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the schemas load, with each type's properties, the dates and the inverses.
func TestLoadSchema(t *testing.T) {
	s, err := loadSchema()
	require.NoError(t, err)

	assert.True(t, Stores("person", "father"))
	assert.False(t, Stores("place", "father"))
	assert.False(t, Stores("chapter", "instance_of"))
	assert.True(t, IsDate("start_time"))
	assert.False(t, IsDate("father"))
	assert.Equal(t, "traditional", Chronology())
	assert.Equal(t, "Born in", Title("place_of_birth"))
	assert.Equal(t, "Date", Title("point_in_time"))
	assert.Equal(t, "Children", Title("children"))
	assert.Empty(t, Title("child"))
	assert.Equal(t, "father and mother", s.inverses["children"])
	assert.Equal(t, "participant, location, time_period and verses", s.inverses["events"])
	assert.Equal(t, "place_of_birth", s.inverses["born_here"])
	assert.Equal(t, "verses and border_of", s.inverses["borders"])
	assert.Equal(t, `a link, such as "[[terah]]"`, s.types[person].properties["father"])
	assert.Equal(t, "a whole number from 0 to 1000", s.types[place].properties["coordinate_confidence"])
}
