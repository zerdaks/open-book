package site

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// a place takes the first kind, in kinds.yaml's order, that lists one of its
// types; one the table lacks is other, and "special" is no kind.
func TestKindOf(t *testing.T) {
	kinds, err := loadKinds(kindsYAML)
	require.NoError(t, err)

	for _, c := range []struct {
		types []string
		want  string
	}{
		{[]string{"hill", "settlement"}, "settlement"},
		{[]string{"well"}, "structure"},
		{[]string{"mountain"}, "landform"},
		{[]string{"spring"}, "water"},
		{[]string{"region"}, "region"},
		{[]string{"tree", "stone heap"}, "other"},
		{[]string{"special", "river"}, "water"},
		{[]string{"special"}, "other"},
		{nil, "other"},
	} {
		assert.Equal(t, c.want, kindOf(kinds, c.types), c.types)
	}
}

// the kinds keep the file's order, which settles a place with several types.
func TestLoadKinds(t *testing.T) {
	kinds, err := loadKinds(kindsYAML)
	require.NoError(t, err)

	names := make([]string, 0, len(kinds))
	for _, k := range kinds {
		names = append(names, k.name)
	}

	assert.Equal(t, []string{"settlement", "region", "water", "landform", "structure"}, names)
}

// a file that is not a map of kinds to lists of types is refused.
func TestLoadKinds_Bad(t *testing.T) {
	for _, data := range []string{"- settlement\n", "settlement: town\n", "a: [\n"} {
		_, err := loadKinds([]byte(data))
		assert.ErrorIs(t, err, errKinds, data)
	}
}
