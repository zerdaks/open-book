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

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

var maps = os.DirFS("../../internal/write/maps")

const genesis12 = "---\naliases: [Genesis 12]\n---\n\n1 Then ==the LORD== said to Abram ^v1\n"

// madeUp returns the ten source files, for one verse that names Abram.
func madeUp(t *testing.T) fstest.MapFS {
	t.Helper()

	files := fstest.MapFS{}

	for name, data := range map[string]string{
		"bsb.txt":                        "Verse\tBerean Standard Bible\r\nGenesis 12:1\tThen the LORD said to Abram\r\n",
		"theographic-people.json":        `[{"id": "recAbraham", "fields": {"name": "Abraham", "displayTitle": "Abraham"}}]`,
		"theographic-places.json":        `[]`,
		"theographic-people-groups.json": `[]`,
		"theographic-events.json":        `[]`,
		"theographic-verses.json":        `[{"id": "recVerse", "fields": {"osisRef": "Gen.12.1", "people": ["recAbraham"]}}]`,
		"tipnr.txt":                      "\n$========== OTHER\nAbib@Exo.13.4-Est=H0024G\tA month\t\t\t\t\t>\t#Name of a month\tTime\n",
		"geocoding-ancient.jsonl":        "",
		"geocoding-modern.jsonl":         "",
		"cross-references.zip":           zipped(t, "From Verse\tTo Verse\tVotes\n"),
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

func TestRun(t *testing.T) {
	var stdout bytes.Buffer

	dir := newVault(t, "a bad note") // the vault's other notes are not read
	require.NoError(t, run([]string{"genesis-12"}, &stdout, madeUp(t), fstest.MapFS{}, maps, dir))
	assert.Equal(t, dir+": notes: 0\n", stdout.String()) // no notes are made yet
	assert.Equal(t, map[string]string{"people/lot.md": "a bad note"}, contents(t, dir))
}

func TestRun_Problems(t *testing.T) {
	tests := map[string]struct {
		people, decisions, current string
		want                       string
	}{
		"a bad source": {
			people: "Abraham",
			want:   "tmp/sources: theographic-people.json: ",
		},
		"sources that disagree": {
			people: "[]",
			want:   "tmp/sources: theographic-verses.json: recVerse: link to a person who is not in Theographic's people",
		},
		"bad decisions": {
			decisions: "people: {Lot: {theographic_id: rec1, nickname: L}}",
			want:      "docs/decisions: genesis-12.yaml",
		},
		"decisions that disagree": {
			decisions: "links: {4: [Abram: Abrham]}",
			want:      `docs/decisions: genesis-12: verse 4: no entry for the name: "Abrham"`,
		},
		"a bad current note": {
			current: "Genesis 12\n",
			want:    "vault: bible/genesis/genesis-12.md: no properties",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			files := madeUp(t)
			if test.people != "" {
				files["theographic-people.json"].Data = []byte(test.people)
			}

			current := genesis12
			if test.current != "" {
				current = test.current
			}

			dir := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "bible", "genesis"), 0o750))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "bible", "genesis", "genesis-12.md"), []byte(current), 0o600))

			var stdout bytes.Buffer

			err := run([]string{"genesis-12"}, &stdout, files, fstest.MapFS{"genesis-12.yaml": {Data: []byte(test.decisions)}}, maps, dir)
			require.ErrorContains(t, err, test.want)
			assert.Empty(t, stdout.String())
			assert.Equal(t, map[string]string{"bible/genesis/genesis-12.md": current}, contents(t, dir), "nothing is written")
		})
	}
}

func TestRun_BadMaps(t *testing.T) {
	err := run([]string{"genesis-12"}, nil, madeUp(t), fstest.MapFS{}, fstest.MapFS{}, t.TempDir())
	require.ErrorContains(t, err, "internal/write/maps: ")
}

func TestRun_NotAChapter(t *testing.T) {
	for _, chapter := range []string{"genesis", "genesis-99", "Genesis 12"} {
		require.ErrorContains(t, run([]string{chapter}, nil, nil, nil, nil, ""), "not a chapter", chapter)
	}
}

func TestRun_Usage(t *testing.T) {
	require.ErrorIs(t, run(nil, nil, nil, nil, nil, ""), errUsage)
	require.ErrorIs(t, run([]string{"genesis-11", "genesis-12"}, nil, nil, nil, nil, ""), errUsage)
}

func TestSaveNotes(t *testing.T) {
	dir := newVault(t, "old")

	root, err := os.OpenRoot(dir)
	require.NoError(t, err)

	defer func() { _ = root.Close() }()

	saved, err := saveNotes(root, &notes.Notes{
		Chapters: map[string]model.Chapter{"1-samuel-3": {Aliases: model.Aliases{"1 Samuel 3"}}},
		People:   map[string]model.Person{"lot": {Aliases: model.Aliases{"Lot"}}},
		Places:   map[string]model.Place{"shiloh": {Aliases: model.Aliases{"Shiloh"}}},
		Groups:   map[string]model.Group{"levites": {Aliases: model.Aliases{"Levites"}}},
		Events:   map[string]model.Event{"call-of-samuel": {Aliases: model.Aliases{"Call of Samuel"}}},
		Periods:  map[string]model.Period{"time-of-judges": {Aliases: model.Aliases{"Time of Judges"}}},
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

	_, err = saveNotes(root, &notes.Notes{People: map[string]model.Person{"lot": {}}})
	require.ErrorContains(t, err, "people/lot.md: save: ")
}
