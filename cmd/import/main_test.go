package main

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const crossReferences = "From Verse\tTo Verse\tVotes\nGen.12.1\tGen.12.2\t14\n"

// madeUp returns the source files, for two verses that name Abram.
func madeUp(t *testing.T) fstest.MapFS {
	t.Helper()

	files := fstest.MapFS{}

	for name, data := range map[string]string{
		"bsb.txt": "Verse\tBerean Standard Bible\r\n" +
			"Genesis 12:1\tThen the LORD said to Abram\r\nGenesis 12:2\tI will make you\r\n",
		"theographic-people.json":        `[{"id": "recAbraham", "fields": {"name": "Abraham", "displayTitle": "Abraham"}}]`,
		"theographic-places.json":        `[]`,
		"theographic-people-groups.json": `[]`,
		"theographic-events.json":        `[]`,
		"theographic-verses.json":        `[{"id": "recVerse", "fields": {"osisRef": "Gen.12.1", "people": ["recAbraham"]}}]`,
		"tipnr.txt":                      "\n$========== OTHER\nAbib@Exo.13.4-Est=H0024G\tA month\t\t\t\t\t>\t#Name of a month\tTime\n",
		"geocoding-ancient.jsonl":        "",
		"geocoding-modern.jsonl":         "",
		"cross-references.zip":           zipped(t, crossReferences),
	} {
		files[name] = &fstest.MapFile{Data: []byte(data)}
	}

	return files
}

// zipped returns the cross-references' archive.
func zipped(t *testing.T, text string) string {
	t.Helper()

	var archive bytes.Buffer

	writer := zip.NewWriter(&archive)

	file, err := writer.Create("cross_references.txt")
	require.NoError(t, err)

	_, err = file.Write([]byte(text))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	return archive.String()
}

func TestRun(t *testing.T) {
	var stdout bytes.Buffer

	dir := filepath.Join(t.TempDir(), "briefs") // it does not exist yet
	require.NoError(t, run([]string{"genesis-12"}, &stdout, madeUp(t), dir))
	assert.Equal(t, dir+"/genesis-12.yaml: verses: 2\n"+dir+"/source-ids.yaml\n", stdout.String())

	brief, err := fs.ReadFile(os.DirFS(dir), "genesis-12.yaml")
	require.NoError(t, err)
	assert.Equal(t, `brief:
  chapter: Genesis 12
  verses:
    - number: "1"
      text: Then the LORD said to Abram
      names:
        theographic:
          - recAbraham
      related_verses:
        - from: Gen.12.1
          to_first: Gen.12.2
          to_last: Gen.12.2
          votes: 14
    - number: "2"
      text: I will make you
  theographic:
    people:
      recAbraham:
        id: recAbraham
        fields:
          name: Abraham
          display_title: Abraham
    places: {}
    groups: {}
    events: {}
  tipnr: {}
  openbible:
    ancient_places: {}
    modern_places: {}
  names:
    recAbraham: Abraham
`, string(brief))

	ids, err := fs.ReadFile(os.DirFS(dir), "source-ids.yaml")
	require.NoError(t, err)
	assert.Equal(t, `theographic:
  people:
    - recAbraham
  places: []
  groups: []
  events: []
tipnr:
  people: []
  places: []
  others:
    - Abib@Exo.13.4-Est
  tribes: []
openbible:
  places: []
  sites: []
`, string(ids))
}

func TestRun_Problems(t *testing.T) {
	tests := map[string]struct {
		file, data, want string
	}{
		"a bad file": {
			file: "theographic-people.json", data: "Abraham",
			want: "tmp/sources: theographic-people.json: ",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "genesis-12.yaml"), []byte("old"), 0o600))

			files := madeUp(t)
			files[test.file].Data = []byte(test.data)

			var stdout bytes.Buffer

			require.ErrorContains(t, run([]string{"genesis-12"}, &stdout, files, dir), test.want)
			assert.Empty(t, stdout.String())

			brief, err := fs.ReadFile(os.DirFS(dir), "genesis-12.yaml")
			require.NoError(t, err)
			assert.Equal(t, "old", string(brief), "the old brief is kept")
		})
	}
}

func TestRun_NoSources(t *testing.T) {
	require.ErrorIs(t, run([]string{"genesis-12"}, nil, fstest.MapFS{}, t.TempDir()), fs.ErrNotExist)
}

func TestRun_CannotWrite(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "genesis-12.yaml"), 0o750))

	var stdout bytes.Buffer

	require.ErrorContains(t, run([]string{"genesis-12"}, &stdout, madeUp(t), dir), "genesis-12.yaml: save: ")
	assert.Empty(t, stdout.String())
}

func TestRun_NotAChapter(t *testing.T) {
	for _, chapter := range []string{"genesis", "genesis-99", "Genesis 12"} {
		require.ErrorContains(t, run([]string{chapter}, nil, nil, ""), "not a chapter", chapter)
	}
}

func TestRun_Usage(t *testing.T) {
	require.ErrorIs(t, run(nil, nil, nil, ""), errUsage)
	require.ErrorIs(t, run([]string{"genesis-11", "genesis-12"}, nil, nil, ""), errUsage)
}
