package main

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

var (
	mappingsFolder = os.DirFS("../../internal/write/mappings")
	noHighlights   = fstest.MapFS{"highlights.yaml": {}}
)

// madeUp returns the chapter's brief, for one verse that names Abram.
func madeUp() fstest.MapFS {
	return fstest.MapFS{"genesis-12.yaml": {Data: []byte(`
brief:
  chapter: Genesis 12
  verses:
    - number: "1"
      text: Then the LORD said to Abram
      names: {theographic: [recAbraham]}
      related_verses: [{link: "[[acts-7#^v3|Acts 7:3]]", score: 14}]
  theographic:
    people: {recAbraham: {id: recAbraham, fields: {name: Abraham}}}
`)}}
}

// newVault returns a vault that holds only Lot's note.
func newVault(t *testing.T, note string) string {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "people"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "people", "lot.md"), []byte(note), 0o600))

	return dir
}

// contents returns what each file in dir holds, by path.
func contents(t *testing.T, dir string) map[string]string {
	t.Helper()

	files := map[string]string{}

	require.NoError(t, fs.WalkDir(os.DirFS(dir), ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		data, err := fs.ReadFile(os.DirFS(dir), file)
		require.NoError(t, err)

		files[file] = string(data)

		return nil
	}))

	return files
}

// TestVault reads the real files, not testdata, since nothing else notices when a note doesn't
// match the decisions.
func TestVault(t *testing.T) {
	want := map[string]string{}

	for file, note := range contents(t, "../../vault") {
		// write makes no borders, works or claims
		if path.Ext(file) == ".md" && !strings.HasPrefix(file, "borders/") && !strings.HasPrefix(file, "works/") && !strings.HasPrefix(file, "claims/") {
			want[file] = note
		}
	}

	dir := t.TempDir()
	docs := os.DirFS("../../docs")
	briefs, decisionsFolder := os.DirFS("../../docs/briefs"), os.DirFS("../../docs/decisions")
	require.NoError(t, run(nil, &bytes.Buffer{}, briefs, decisionsFolder, mappingsFolder, docs, dir))
	assert.Equal(t, want, contents(t, dir))
}

func TestRun(t *testing.T) {
	var stdout bytes.Buffer

	dir := newVault(t, "a bad note") // it is deleted, not read
	decisionsFolder := fstest.MapFS{"genesis-12.yaml": {}}
	require.NoError(t, run(nil, &stdout, madeUp(), decisionsFolder, mappingsFolder, noHighlights, dir))
	assert.Equal(t, dir+": notes: 1\n", stdout.String())
	assert.Equal(t, map[string]string{
		"bible/genesis/genesis-12.md": "---\naliases:\n  - Genesis 12\n---\n\n1 Then the LORD said to Abram ^v1\n" +
			"\n## Cross-references\n\n- Verse 1: [[acts-7#^v3|Acts 7:3]] (14)\n",
	}, contents(t, dir))
}

func TestRun_TwoChapters(t *testing.T) {
	briefs := madeUp()
	briefs["genesis-11.yaml"] = &fstest.MapFile{Data: []byte(`
brief:
  chapter: Genesis 11
  verses: [{number: "28", text: in Ur of the Chaldeans}]
`)}

	// Only Genesis 12 links to the Chaldeans, whose entry is in Genesis 11's file.
	decisionsFolder := fstest.MapFS{
		"genesis-11.yaml": {Data: []byte("groups: {Chaldeans: {theographic_id: recChaldeans, wikidata: ~}}")},
		"genesis-12.yaml": {Data: []byte("links: {1: [LORD: Chaldeans]}")},
	}

	highlightsFolder := fstest.MapFS{"highlights.yaml": {Data: []byte(`
- {chapter: genesis-11, verses: [{verse: 28, highlights: [Ur]}]}
- {chapter: genesis-12, verses: [{verse: 1, highlights: [the LORD]}]}
`)}}

	dir := t.TempDir()

	var stdout bytes.Buffer

	require.NoError(t, run(nil, &stdout, briefs, decisionsFolder, mappingsFolder, highlightsFolder, dir))
	assert.Equal(t, dir+": notes: 3\n", stdout.String())

	files := contents(t, dir)
	assert.Len(t, files, 3)
	assert.Contains(t, files["bible/genesis/genesis-11.md"], "28 in ==Ur== of the Chaldeans ^v28\n")
	assert.Contains(t, files["bible/genesis/genesis-12.md"], "1 Then ==the [[chaldeans|LORD]]== said to Abram ^v1\n")
	assert.Contains(t, files["groups/chaldeans.md"], "- recChaldeans\n")
}

func TestRun_RenamedEntry(t *testing.T) {
	dir := t.TempDir()

	for _, name := range []string{"Old Name", "New Name"} {
		decisionsFolder := fstest.MapFS{"genesis-12.yaml": {
			Data: []byte("groups: {" + name + ": {theographic_id: recChaldeans, wikidata: ~}}\nlinks: {1: [LORD: " + name + "]}"),
		}}
		require.NoError(t, run(nil, &bytes.Buffer{}, madeUp(), decisionsFolder, mappingsFolder, noHighlights, dir))
	}

	files := contents(t, dir)
	assert.Contains(t, files, "groups/new-name.md")
	assert.NotContains(t, files, "groups/old-name.md")
}

func TestRun_Problems(t *testing.T) {
	tests := map[string]struct {
		brief, decisions, highlights string
		want                         string
	}{
		"a bad brief": {
			brief: "Abraham",
			want:  "docs/briefs: genesis-12.yaml: ",
		},
		"bad decisions": {
			decisions: "people: {Lot: {theographic_id: rec1, wikidata: ~, nickname: L}}",
			want:      "docs/decisions: genesis-12.yaml",
		},
		"bad highlights": {
			highlights: "[{chapter: genesis-12}]",
			want:       "docs: highlights.yaml: ",
		},
		"a highlight not found": {
			highlights: "[{chapter: genesis-12, verses: [{verse: 1, highlights: [God said]}]}]",
			want:       `genesis-12: chapter: verse 1: highlight not found: "God said"`,
		},
		"words not found": {
			decisions: "links: {1: [Abraham: ~]}",
			want:      `genesis-12: chapter: verse 1: words not found: "Abraham"`,
		},
		"a bad new note": {
			brief: `
brief:
  chapter: Genesis 12
  theographic:
    events:
      recAltar: {id: recAltar, fields: {title: Altar, point_in_time: -1921, verses: ["[[genesis-12#^v7|Genesis 12:7]]"]}}
      recCall: {id: recCall, fields: {title: Call, point_in_time: -1921}}
`,
			decisions: "events: {Altar at Shechem: {theographic_id: recAltar, wikidata: ~}, Call of Abram: {theographic_id: recCall, wikidata: ~}}",
			want:      "genesis-12: events/call-of-abram.md: properties: ",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			files := madeUp()
			if test.brief != "" {
				files["genesis-12.yaml"].Data = []byte(test.brief)
			}

			decisionsFolder := fstest.MapFS{"genesis-12.yaml": {Data: []byte(test.decisions)}}
			highlightsFolder := fstest.MapFS{"highlights.yaml": {Data: []byte(test.highlights)}}

			var stdout bytes.Buffer

			err := run(nil, &stdout, files, decisionsFolder, mappingsFolder, highlightsFolder, t.TempDir())
			require.ErrorContains(t, err, test.want)
			assert.Empty(t, stdout.String())
		})
	}
}

func TestRun_NoBrief(t *testing.T) {
	dir := newVault(t, "Lot")

	err := run(nil, nil, madeUp(), fstest.MapFS{"genesis-13.yaml": {}}, mappingsFolder, noHighlights, dir)
	require.ErrorIs(t, err, fs.ErrNotExist)
	require.ErrorContains(t, err, "docs/briefs: reading brief: open genesis-13.yaml: ")
	assert.Empty(t, contents(t, dir), "nothing is written")
}

func TestRun_BadMappings(t *testing.T) {
	err := run(nil, nil, madeUp(), fstest.MapFS{}, fstest.MapFS{}, noHighlights, t.TempDir())
	require.ErrorContains(t, err, "internal/write/mappings: ")
}

func TestRun_Usage(t *testing.T) {
	require.ErrorIs(t, run([]string{"genesis-11"}, nil, nil, nil, nil, nil, ""), errUsage)
}

func TestDeleteFiles(t *testing.T) {
	dir := t.TempDir()

	for _, folder := range []string{"bible/genesis", "borders", "people", "places", "groups", "events", "periods", "works", "claims"} {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, folder), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, folder, "note.md"), []byte("old"), 0o600))
	}

	root, err := os.OpenRoot(dir)
	require.NoError(t, err)

	defer func() { _ = root.Close() }()

	require.NoError(t, deleteFiles(root))
	assert.Equal(t, map[string]string{"borders/note.md": "old", "works/note.md": "old", "claims/note.md": "old"}, contents(t, dir))
}

func TestSaveNotes(t *testing.T) {
	dir := newVault(t, "old")

	root, err := os.OpenRoot(dir)
	require.NoError(t, err)

	defer func() { _ = root.Close() }()

	schemas, err := model.LoadSchemas(model.SchemaFiles)
	require.NoError(t, err)

	sources, ids := []string{"Theographic Bible Metadata"}, []string{"rec1"}

	saved, err := saveNotes(root, schemas, &notes.Notes{
		Chapters: map[string]model.Chapter{"1-samuel-3": {Aliases: model.Aliases{"1 Samuel 3"}}},
		People: map[string]model.Person{"lot": {
			Aliases: model.Aliases{"Lot"}, Sources: sources, TheographicID: ids,
		}},
		Places: map[string]model.Place{"shiloh": {
			Aliases: model.Aliases{"Shiloh"}, Sources: sources, TheographicID: ids,
		}},
		Groups: map[string]model.Group{"levites": {
			Aliases: model.Aliases{"Levites"}, Sources: sources, TheographicID: ids,
		}},
		Events: map[string]model.Event{"call-of-samuel": {
			Aliases: model.Aliases{"Call of Samuel"},
			Verses:  []model.Link{{Note: "1-samuel-3", Verse: "v1", Text: "1 Samuel 3:1"}},
			Sources: sources, TheographicID: ids,
		}},
		Periods: map[string]model.Period{"time-of-judges": {
			Aliases: model.Aliases{"Time of Judges"}, Sources: sources, TheographicID: ids,
		}},
	})
	require.NoError(t, err)
	assert.Equal(t, 6, saved)

	files := contents(t, dir)
	assert.Len(t, files, 6)

	for file, name := range map[string]string{
		"bible/1-samuel/1-samuel-3.md": "1 Samuel 3",
		"people/lot.md":                "Lot",
		"places/shiloh.md":             "Shiloh",
		"groups/levites.md":            "Levites",
		"events/call-of-samuel.md":     "Call of Samuel",
		"periods/time-of-judges.md":    "Time of Judges",
	} {
		assert.Contains(t, files[file], "- "+name+"\n", file)
	}
}

func TestSaveNotes_CannotWrite(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "people", "lot.md"), 0o750))

	root, err := os.OpenRoot(dir)
	require.NoError(t, err)

	defer func() { _ = root.Close() }()

	schemas, err := model.LoadSchemas(model.SchemaFiles)
	require.NoError(t, err)

	sources, ids := []string{"Theographic Bible Metadata"}, []string{"rec1"}

	_, err = saveNotes(root, schemas, &notes.Notes{People: map[string]model.Person{"lot": {
		Aliases: model.Aliases{"Lot"}, Sources: sources, TheographicID: ids,
	}}})
	require.ErrorContains(t, err, "people/lot.md: save: ")
}
