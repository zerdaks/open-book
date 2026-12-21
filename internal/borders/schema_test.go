package borders

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the design's example has the form of borders.schema.yaml.
func TestCheckShape_Example(t *testing.T) {
	assert.Empty(t, CheckShape([]byte(`Canaan:
  - verses: [19]
    border_places: [Sidon, Gerar, Gaza, Sodom, Gomorrah, Admah, Zeboiim, Lasha]
Haran (city):
  - verses: [31, 32]
    border_places: [Ur, Haran (city), Canaan]
`)))
}

// a misshapen file is reported, each problem with its region and description.
func TestCheckShape_Problems(t *testing.T) {
	const regions = "the file must be a map of each region's readable name to its descriptions, not empty: " +
		"a chapter that describes no border has no borders file"

	for _, test := range []struct{ name, file string }{
		{`Canaan, description 1: has no border_places`, "Canaan:\n  - verses: [19]\n"},
		{`Canaan, description 1: has verses "nineteen", which is not a verse number, such as 19`,
			"Canaan:\n  - verses: [nineteen]\n    border_places: [Sidon, Gaza, Lasha]\n"},
		{`Canaan, description 2: cannot have notes`,
			"Canaan:\n  - verses: [19]\n    border_places: [Sidon, Gaza, Lasha]\n  - verses: [20]\n    border_places: [Sidon, Gaza, Lasha]\n    notes: later\n"},
		{`Canaan, description 1: has border_places "Sidon", which is not a list of three or more readable names, such as [Sidon, Gerar, Gaza]`,
			"Canaan:\n  - verses: [19]\n    border_places: Sidon\n"},
		{`Canaan, description 1: must be a description, with verses and border_places`, "Canaan:\n  - [19]\n"},
		{`Canaan: must be a list of one or more descriptions`, "Canaan:\n  verses: [19]\n"},
		{regions, "- Canaan\n"},
		{regions, ""},
	} {
		assert.Equal(t, []string{test.name}, CheckShape([]byte(test.file)), test.name)
	}

	problems := CheckShape([]byte("Canaan: ["))
	require.Len(t, problems, 1)
	assert.Contains(t, problems[0], "yaml: line 1:")
}
