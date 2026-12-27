package decisions

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/decision"
)

func TestLoad(t *testing.T) {
	all, err := load(map[string]string{
		"genesis-11.yaml": `
people: {Abraham: {theographic_id: rec1}}
places: {Haran (city): {theographic_id: rec2}}
groups: {Chaldeans: {theographic_id: rec3}}
events: {Tower of Babel: {theographic_id: rec4}}
periods: {Lifetime of Abraham: {theographic_id: rec5}}
links: {31: [Abram: Abraham, Haran: Haran (city)]}
skip: {rec9: everywhere}
`,
		"genesis-12.yaml": `
people: {Hagar: {theographic_id: rec6}}
links: {1: [Abram: Abraham]}
skip: {rec9: [2]}
`,
		"genesis-13.yaml": "# names nobody\n",
		"notes.txt":       "not a decisions file",
	})
	require.NoError(t, err)

	assert.Equal(t, &Decisions{
		People: map[string]decision.Person{
			"Abraham": {TheographicID: decision.OneOrMore{"rec1"}},
			"Hagar":   {TheographicID: decision.OneOrMore{"rec6"}},
		},
		Places:  map[string]decision.Place{"Haran (city)": {TheographicID: decision.OneOrMore{"rec2"}}},
		Groups:  map[string]decision.Group{"Chaldeans": {TheographicID: decision.OneOrMore{"rec3"}}},
		Events:  map[string]decision.Event{"Tower of Babel": {TheographicID: decision.OneOrMore{"rec4"}}},
		Periods: map[string]decision.Period{"Lifetime of Abraham": {TheographicID: decision.OneOrMore{"rec5"}}},
		Links: map[string]map[int][]decision.Link{
			"genesis-11": {31: {{Words: "Abram", Name: "Abraham"}, {Words: "Haran", Name: "Haran (city)"}}},
			"genesis-12": {1: {{Words: "Abram", Name: "Abraham"}}},
			"genesis-13": nil,
		},
		Skips: map[string]map[string]decision.Skip{
			"genesis-11": {"rec9": {Everywhere: true}},
			"genesis-12": {"rec9": {Verses: []int{2}}},
			"genesis-13": nil,
		},
	}, all)
}

func TestLoad_Refuses(t *testing.T) {
	tests := map[string]struct {
		files map[string]string
		want  []string
	}{
		"a bad file": {
			map[string]string{"genesis-11.yaml": "people: {Lot: {nickname: L}}"},
			[]string{"genesis-11.yaml", "nickname"},
		},
		"a file not named after a chapter": {
			map[string]string{"genesis-51.yaml": ""},
			[]string{"genesis-51.yaml", "not a chapter"},
		},
		"a name that makes no file name": {
			map[string]string{"genesis-11.yaml": `people: {"(?)": {theographic_id: rec1}}`},
			[]string{"genesis-11.yaml", errNoFileName.Error(), `"(?)"`},
		},
		"a name decided in two chapters": {
			map[string]string{
				"genesis-11.yaml": "people: {Lot: {theographic_id: rec1}}",
				"genesis-12.yaml": "people: {Lot: {theographic_id: rec1}}",
			},
			[]string{"genesis-12.yaml", errUsedFileName.Error(), `"Lot"`, "genesis-11.yaml"},
		},
		"two types with one file name": {
			map[string]string{"genesis-11.yaml": `
people: {Haran-city: {theographic_id: rec1}}
places: {Haran (city): {theographic_id: rec2}}
`},
			[]string{"genesis-11.yaml", errUsedFileName.Error(), `"Haran (city)"`, `"Haran-city"`},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := load(test.files)
			for _, want := range test.want {
				require.ErrorContains(t, err, want)
			}
		})
	}
}

func TestLoad_RefusesAMissingFolder(t *testing.T) {
	_, err := Load(os.DirFS("missing"))
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func load(files map[string]string) (*Decisions, error) {
	folder := fstest.MapFS{}
	for name, data := range files {
		folder[name] = &fstest.MapFile{Data: []byte(data)}
	}

	return Load(folder)
}

func TestDecisions_InChapter(t *testing.T) {
	genesis11, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	chaldeans, terah, ur := decision.Group{Wikidata: "Q1"}, decision.Person{Wikidata: "Q2"}, decision.Place{Wikidata: "Q3"}
	all := &Decisions{
		Groups: map[string]decision.Group{"Chaldeans": chaldeans, "Hebrews": {}},
		People: map[string]decision.Person{"Terah": terah, "Mamre": {}, "Hagar": {}},
		Places: map[string]decision.Place{"Ur (city)": ur, "Hobah": {}},
		Links: map[string]map[int][]decision.Link{
			"genesis-11": {
				28: {{Words: "Terah", Name: "Terah"}, {Words: "Ur", Name: "Ur (city)"}, {Words: "Chaldeans", Name: "Chaldeans"}},
				31: {{Words: "Terah", Name: "Terah"}, {Words: "Haran"}},
			},
			"genesis-14": {13: {{Words: "Hebrew", Name: "Hebrews"}, {Words: "Mamre", Name: "Mamre"}, {Words: "Hobah", Name: "Hobah"}}},
		},
	}

	assert.Equal(t, map[string]decision.Group{"Chaldeans": chaldeans}, all.GroupsIn(genesis11))
	assert.Equal(t, map[string]decision.Person{"Terah": terah}, all.PeopleIn(genesis11))
	assert.Equal(t, map[string]decision.Place{"Ur (city)": ur}, all.PlacesIn(genesis11))
}

func TestDecisions_InChapter_RealFiles(t *testing.T) {
	genesis11, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	all, err := Load(os.DirFS("../../docs/decisions"))
	require.NoError(t, err)

	assert.Len(t, all.GroupsIn(genesis11), 1)
	assert.Len(t, all.PeopleIn(genesis11), 16)
	assert.Len(t, all.PlacesIn(genesis11), 5)
}
