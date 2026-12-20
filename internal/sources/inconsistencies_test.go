package sources

import (
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// loadWith reads the excerpts in testdata with the inconsistencies in yaml,
// and those in testdata/inconsistencies.yaml.
func loadWith(t *testing.T, yaml string) (*Library, error) {
	t.Helper()

	inc, err := ReadInconsistencies(strings.NewReader(yaml))
	require.NoError(t, err)

	f, err := os.Open("testdata/inconsistencies.yaml")
	require.NoError(t, err)

	defer func() { _ = f.Close() }()

	excerpt, err := ReadInconsistencies(f)
	require.NoError(t, err)

	if inc.Relations == nil {
		inc.Relations = map[string]map[string]string{}
	}

	for source, relations := range excerpt.Relations {
		if inc.Relations[source] == nil {
			inc.Relations[source] = map[string]string{}
		}

		maps.Copy(inc.Relations[source], relations)
	}

	return Load(os.DirFS("testdata"), inc)
}

func TestReadInconsistencies_Errors(t *testing.T) {
	for name, yaml := range map[string]string{
		"not YAML":                    "verses: [",
		"unknown field":               "verse: {}",
		"unknown source":              "verses:\n  bsb:\n    Gen.1.1: Gen.1.2",
		"bad verse":                   "verses:\n  tipnr:\n    Gen.1: Gen.1.2",
		"names of another source":     "names:\n  theographic:\n    (Mount )Seir: Mount Seir",
		"name still marked up":        "names:\n  tipnr:\n    (Mount )Seir: (Mount) Seir",
		"relations of another source": "relations:\n  theographic:\n    Terah@Gen.11.24-Luk: \"\"",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ReadInconsistencies(strings.NewReader(yaml))
			assert.ErrorIs(t, err, ErrInconsistency)
		})
	}
}

// a listed verse moves wherever it appears.
func TestLoad_MovesVerses(t *testing.T) {
	lib, err := loadWith(t, "verses:\n  cross-references:\n    Exod.31.18: Gen.12.2\n    Gen.1.1: Gen.12.3\n")
	require.NoError(t, err)

	moved := lib.CrossReferences[2]
	assert.Equal(t, "Gen.12.3", moved.From.String())
	assert.Equal(t, "Gen.12.2", moved.To.String())
	assert.Equal(t, "Gen.12.2", moved.ToEnd.String())
}

// an entry that no longer applies stops the load.
func TestLoad_StaleInconsistencies(t *testing.T) {
	for name, tc := range map[string]struct{ yaml, want string }{
		"unused verse": {"verses:\n  geocoding:\n    Gen.1.1: Gen.12.2\n", "no reference to Gen.1.1 is left"},
		"verse it has": {"verses:\n  tipnr:\n    Gen.12.1: Gen.12.2\n", "Gen.12.1 is a verse of the Berean Standard Bible"},
		"verse it lacks": {
			"verses:\n  cross-references:\n    Gen.1.1: Gen.1.2\n", "Gen.1.2 is not a verse of the Berean Standard Bible",
		},
		"unused name": {"names:\n  tipnr:\n    (Mount )Seir: Mount Seir\n", `no name is written "(Mount )Seir"`},
		"relation with a record": {
			"relations:\n  tipnr:\n    Abraham@Gen.11.26-1Pe: \"\"\n", `"Abraham@Gen.11.26-1Pe" is a record or no link names it`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := loadWith(t, tc.yaml)
			require.ErrorIs(t, err, ErrInconsistency)
			assert.ErrorContains(t, err, tc.want)
		})
	}
}

// a Theographic reference that cannot be read stops the load.
func TestLoad_UnreadableReference(t *testing.T) {
	lib := &Library{TheographicVerses: []TheographicVerse{{OSIS: "Gen.12"}}}
	_, err := lib.apply(nil)
	require.ErrorIs(t, err, errRef)

	lib = &Library{AncientPlaces: []AncientPlace{{ID: "a1", Verses: []string{"Genesis 12:4"}}}}
	_, err = lib.apply(nil)
	assert.ErrorIs(t, err, errRef)
}

// TIPNR's verse 0, a psalm's title, moves as listed.
func TestLoad_PsalmTitle(t *testing.T) {
	entities, err := ReadTIPNR(strings.NewReader("$========== PERSON(s)\n" +
		"David@Rut.4.17-Rev=H1732\tKing\t\t\t\t\t>\n" +
		"– Named\tDavid@Rut.4.17-Rev\tH1732\tDavid =ESV\tPsa.3.0\n"))
	require.NoError(t, err)

	inc, err := ReadInconsistencies(strings.NewReader("verses:\n  tipnr:\n    Ps.3.0: Ps.3.1\n"))
	require.NoError(t, err)

	lib := &Library{TIPNR: entities, Verses: []Verse{{Ref: Ref{Book: "Ps", Chapter: 3, Verse: 1}}}}
	used, err := lib.apply(inc)
	require.NoError(t, err)
	assert.Equal(t, "Ps.3.1", lib.TIPNR[0].Forms[0].Mentions[0].Ref.String())
	assert.NoError(t, inc.check(lib.Verses, used))
}

// TIPNR's marked-up names are read as listed, or left alone if listed as "".
func TestLoad_MarkedUpNames(t *testing.T) {
	library := func() *Library {
		return &Library{TIPNR: []TIPNREntity{{Forms: []TIPNRForm{
			{Name: "(Mount )Seir", OtherNames: []string{"Water (Gate)", "Seir"}},
			{Name: "Pur (lot)", OtherNames: []string{"men of/ Tob"}},
		}}}}
	}

	inc, err := ReadInconsistencies(strings.NewReader(
		"names:\n  tipnr:\n    (Mount )Seir: Mount Seir\n    Water (Gate): Water Gate\n    Pur (lot): \"\"\n"))
	require.NoError(t, err)

	lib := library()
	used, err := lib.apply(inc)
	require.NoError(t, err)
	require.NoError(t, inc.check(lib.Verses, used))
	assert.Equal(t, []TIPNRForm{
		{Name: "Mount Seir", OtherNames: []string{"Water Gate", "Seir"}},
		{Name: "Pur (lot)", OtherNames: []string{"men of/ Tob"}},
	}, lib.TIPNR[0].Forms)

	inc, err = ReadInconsistencies(strings.NewReader("names:\n  tipnr:\n    (Mount )Seir: Mount Seir\n"))
	require.NoError(t, err)

	_, err = library().apply(inc)
	require.ErrorIs(t, err, ErrInconsistency)
	assert.ErrorContains(t, err, `"Water (Gate)" is not listed`)
}

// a TIPNR link to no record stops the load unless listed, and a listed one is
// pointed at the record it means, or left alone if listed as "".
func TestLoad_BrokenRelations(t *testing.T) {
	library := func() *Library {
		return &Library{TIPNR: []TIPNREntity{
			{ID: "Tehinnah@1Ch.4.12"},
			{ID: "Ir-nahash@1Ch.4.12", Fathers: []Relation{{ID: "Tehinnah@1Ch.4.12=H8468"}}},
			{ID: "Hodiah@1Ch.4.19", Offspring: []Relation{{ID: "Maacathites@2Sa.23.34-Jer", Marks: "?"}}},
		}}
	}

	inc, err := ReadInconsistencies(strings.NewReader("relations:\n  tipnr:\n" +
		"    Tehinnah@1Ch.4.12=H8468: Tehinnah@1Ch.4.12\n    Maacathites@2Sa.23.34-Jer: \"\"\n"))
	require.NoError(t, err)

	lib := library()
	used, err := lib.apply(inc)
	require.NoError(t, err)
	require.NoError(t, inc.check(lib.Verses, used))
	assert.Equal(t, []Relation{{ID: "Tehinnah@1Ch.4.12"}}, lib.TIPNR[1].Fathers)
	assert.Equal(t, []Relation{{ID: "Maacathites@2Sa.23.34-Jer", Marks: "?"}}, lib.TIPNR[2].Offspring)

	for name, tc := range map[string]struct{ yaml, want string }{
		"unlisted": {
			"relations:\n  tipnr:\n    Tehinnah@1Ch.4.12=H8468: Tehinnah@1Ch.4.12\n",
			`"Maacathites@2Sa.23.34-Jer" names no record and is not listed`,
		},
		"no record either": {
			"relations:\n  tipnr:\n    Tehinnah@1Ch.4.12=H8468: Tehinnah\n    Maacathites@2Sa.23.34-Jer: \"\"\n",
			`"Tehinnah" is not a record either`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			inc, err := ReadInconsistencies(strings.NewReader(tc.yaml))
			require.NoError(t, err)

			_, err = library().apply(inc)
			require.ErrorIs(t, err, ErrInconsistency)
			assert.ErrorContains(t, err, tc.want)
		})
	}
}

// the built-in file can be read.
func TestInconsistenciesFile(t *testing.T) {
	_, err := ReadInconsistencies(BuiltInInconsistencies())
	assert.NoError(t, err)
}
