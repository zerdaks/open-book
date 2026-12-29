package highlights

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
)

func TestLoad_RealFile(t *testing.T) {
	_, err := Load(os.DirFS("../../docs"))
	require.NoError(t, err)
}

func TestLoad(t *testing.T) {
	all, err := Load(fstest.MapFS{"highlights.yaml": {Data: []byte(`
- chapter: genesis-11
  verses:
    - {verse: 4, highlights: [a city, a tower]}
    - {verse: 9, highlights: [Babel]}
`)}})
	require.NoError(t, err)
	assert.Equal(t, Highlights{{Chapter: "genesis-11", Verses: []Verse{
		{Verse: 4, Highlights: []string{"a city", "a tower"}},
		{Verse: 9, Highlights: []string{"Babel"}},
	}}}, all)
}

func TestLoad_EmptyFile(t *testing.T) {
	all, err := Load(fstest.MapFS{"highlights.yaml": {Data: []byte("# nothing yet")}})
	require.NoError(t, err)
	assert.Empty(t, all)
}

func TestLoad_NoFile(t *testing.T) {
	_, err := Load(fstest.MapFS{})
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func TestLoad_Problems(t *testing.T) {
	const babel = "{chapter: genesis-11, verses: [{verse: 9, highlights: [Babel]}]}"

	tests := map[string]struct {
		file, want string
	}{
		"not YAML":           {"- chapter: [", "yaml: "},
		"no such chapter":    {"[{chapter: genesis-51, verses: [{verse: 4, highlights: [a city]}]}]", `not a chapter: "genesis-51"`},
		"no highlights":      {"[{chapter: genesis-11, verses: [{verse: 4}]}]", "missing property 'highlights'"},
		"a blank highlight":  {`[{chapter: genesis-11, verses: [{verse: 4, highlights: [" "]}]}]`, "does not match pattern"},
		"an unknown field":   {"[{chapter: genesis-11, verse: 4}]", "'verse' not allowed"},
		"not a whole number": {"[{chapter: genesis-11, verses: [{verse: 2.5, highlights: [a city]}]}]", "want integer"},
		"the same chapter":   {"[" + babel + ", " + babel + "]", "failed on the 'unique' tag"},
		"the same verse":     {"[{chapter: genesis-11, verses: [{verse: 9, highlights: [a]}, {verse: 9, highlights: [b]}]}]", "failed on the 'unique' tag"},
		"the same highlight": {"[{chapter: genesis-11, verses: [{verse: 9, highlights: [a, a]}]}]", "items at 0 and 1 are equal"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Load(fstest.MapFS{"highlights.yaml": {Data: []byte(test.file)}})
			require.ErrorContains(t, err, "highlights.yaml: ")
			require.ErrorContains(t, err, test.want)
		})
	}
}

func TestIn(t *testing.T) {
	verses := []Verse{{Verse: 9, Highlights: []string{"Babel"}}}
	all := Highlights{{Chapter: "genesis-1"}, {Chapter: "genesis-11", Verses: verses}}

	genesis11, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)
	assert.Equal(t, verses, all.In(genesis11))

	genesis12, err := bible.ParseChapter("genesis-12")
	require.NoError(t, err)
	assert.Empty(t, all.In(genesis12))
}

func TestMark(t *testing.T) {
	const text = "Haran died in his native land, in Ur"

	tests := map[string]struct {
		highlights    []string
		want, wantErr string
	}{
		"none":                   {want: text},
		"two":                    {highlights: []string{"died", "Ur"}, want: "Haran ==died== in his native land, in ==Ur=="},
		"one that appears twice": {highlights: []string{"in"}, want: "Haran died ==in== his native land, ==in== Ur"},
		"not in the verse":       {highlights: []string{"Terah"}, wantErr: `highlight not found: "Terah"`},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			marked, err := Verse{Highlights: test.highlights}.Mark(text)
			if test.wantErr != "" {
				require.EqualError(t, err, test.wantErr)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.want, marked)
		})
	}
}
