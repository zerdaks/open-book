package mapdata

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/model"
)

func TestKindOf(t *testing.T) {
	tests := []struct {
		types []string
		want  Kind
	}{
		{[]string{"region", "settlement"}, Settlement}, // Ur
		{[]string{"hill", "settlement"}, Settlement},
		{[]string{"special", "river"}, Water},
		{[]string{"structure"}, Structure},
		{[]string{"tree", "special"}, Other},
	}
	for _, tt := range tests {
		got, err := kindOf(tt.types)
		require.NoError(t, err)
		assert.Equal(t, tt.want, got, tt.types)
	}
}

func TestKinds_HaveEveryPlaceType(t *testing.T) {
	schema, err := model.SchemaFiles.ReadFile("common.schema.yaml")
	require.NoError(t, err)

	_, after, _ := strings.Cut(string(schema), "\n  place-type:\n")
	_, after, _ = strings.Cut(after, "enum:\n      [")
	list, _, found := strings.Cut(after, "]")
	require.True(t, found)

	want := strings.Split(strings.Join(strings.Fields(list), " "), ", ")

	assert.ElementsMatch(t, want, slices.Collect(maps.Keys(kinds)))
}
