package borders

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the embedded borders.yaml loads, with a rule for every field.
func TestLoadSchema_BordersYAML(t *testing.T) {
	s, err := loadSchema(bordersSchema)
	require.NoError(t, err)

	assert.Equal(t, "verse", s.Fields["verses"].Form)
	assert.Equal(t, "name", s.Fields["border_places"].Form)
	assert.True(t, s.Forms["verse"].re.MatchString("19"))
	assert.False(t, s.Forms["verse"].re.MatchString("0"))
	assert.True(t, s.Forms["name"].re.MatchString("Haran (city)"))
	assert.False(t, s.Forms["name"].re.MatchString(" Sidon"))
}

func TestLoadSchema_Errors(t *testing.T) {
	valid := string(bordersSchema)

	for _, test := range []struct{ old, replacement, want string }{
		{"    pattern: ^[1-9][0-9]*$\n", "    pattern: ^[\n", `form "verse" needs a valid pattern`},
		{"    form: verse\n", "    form: number\n", `verses: unknown form "number"`},
		{"  border_places:\n", "  sites:\n", `field "border_places" is missing`},
		{"regions: >-", "keys: >-", "field keys not found"},
	} {
		require.Equal(t, 1, strings.Count(valid, test.old), test.old)

		_, err := loadSchema([]byte(strings.Replace(valid, test.old, test.replacement, 1)))
		require.ErrorIs(t, err, errSchema, test.want)
		assert.ErrorContains(t, err, test.want)
	}
}

// the design's example has the form of borders.yaml.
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
	for _, test := range []struct{ name, file string }{
		{`Canaan, description 1: missing "border_places"`, "Canaan:\n  - verses: [19]\n"},
		{`Canaan, description 1: "verses" has "nineteen", which is not a verse number, such as 19`,
			"Canaan:\n  - verses: [nineteen]\n    border_places: [Sidon, Gaza, Lasha]\n"},
		{`Canaan, description 2: unknown field "notes"`,
			"Canaan:\n  - verses: [19]\n    border_places: [Sidon, Gaza, Lasha]\n  - verses: [20]\n    border_places: [Sidon, Gaza, Lasha]\n    notes: later\n"},
		{`Canaan, description 1: "border_places" must be a list of one or more values, each a readable name, such as Sidon`,
			"Canaan:\n  - verses: [19]\n    border_places: Sidon\n"},
		{`Canaan, description 1: must have the fields verses and border_places`, "Canaan:\n  - [19]\n"},
		{`Canaan: must be a list of one or more descriptions`, "Canaan:\n  verses: [19]\n"},
		{`line 1: the file must map each region's readable name to its descriptions`, "- Canaan\n"},
		{`the file is empty: a chapter that describes no border has no borders file`, ""},
	} {
		assert.Equal(t, []string{test.name}, CheckShape([]byte(test.file)), test.name)
	}

	problems := CheckShape([]byte("Canaan: ["))
	require.Len(t, problems, 1)
	assert.Contains(t, problems[0], "yaml: line 1:")
}
