package main

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sources = "sources: [TIPNR]\nwikidata: Q1\n---\n"

var docsFolder = fstest.MapFS{"relations.json": {Data: []byte(`{
	"notes": {"eli": {"children": ["[[samuel]]"]}},
	"events": ["[[call-of-samuel]]"],
	"periods": ["[[time-of-judges]]"]
}`)}}

func madeUp() fstest.MapFS {
	return fstest.MapFS{
		"bible/1-samuel/1-samuel-3.md": {Data: []byte("---\naliases: [1 Samuel 3]\n---\n\n1 [[samuel|Samuel]] was in [[shiloh|Shiloh]]. ^v1\n")},
		"people/samuel.md":             {Data: []byte("---\naliases: [Samuel]\ninstance_of: person\n" + sources)},
		"places/shiloh.md":             {Data: []byte("---\naliases: [Shiloh]\ninstance_of: place\nplace_type: [settlement]\ncoordinate_location: [32.05, 35.28]\ncoordinate_confidence: 500\n" + sources)},
		"places/eden.md":               {Data: []byte("---\naliases: [Eden]\ninstance_of: place\ncoordinate_location: []\ntheographic_id: [rec1]\n" + sources)},
		"groups/levites.md":            {Data: []byte("---\naliases: [Levites]\ninstance_of: group\n" + sources)},
		"events/call-of-samuel.md":     {Data: []byte("---\naliases: [Call of Samuel]\ninstance_of: event\nverses: [\"[[1-samuel-3#^v1|1 Samuel 3:1]]\"]\n" + sources)},
		"periods/time-of-judges.md":    {Data: []byte("---\naliases: [Time of Judges]\ninstance_of: period\n" + sources)},
		"claims/samuel-was-twelve.md":  {Data: []byte("---\naliases: [Samuel was twelve]\ninstance_of: claim\nstated_in: \"[[antiquities|Antiquities]]\"\nsection_verse_paragraph_or_clause: \"5.10\"\nmain_subject: [\"[[1-samuel-3#^v1|1 Samuel 3:1]]\"]\nexplanation: Samuel gives no age.\n---\n")},
	}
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

	dir := t.TempDir()
	require.NoError(t, run(nil, &stdout, madeUp(), docsFolder, dir))
	assert.Equal(t, dir+"/src/data: pages: 14\n"+dir+"/public/places.json: places: 1\n", stdout.String())

	files := contents(t, dir)
	assert.Equal(t, []string{
		"public/places.json",
		"src/data/bible/1-samuel/3.json",
		"src/data/claims/samuel-was-twelve.json",
		"src/data/events.json",
		"src/data/events/call-of-samuel.json",
		"src/data/groups.json",
		"src/data/groups/levites.json",
		"src/data/home.json",
		"src/data/people.json",
		"src/data/people/samuel.json",
		"src/data/periods.json",
		"src/data/periods/time-of-judges.json",
		"src/data/places.json",
		"src/data/places/eden.json",
		"src/data/places/shiloh.json",
	}, slices.Sorted(maps.Keys(files)))

	want := map[string]string{ // each page shows its own notes
		"home":                     `"href":"/bible/1-samuel/3/"`,
		"people":                   `"href":"/people/samuel/"`,
		"places":                   `"href":"/places/shiloh/"`,
		"groups":                   `"href":"/groups/levites/"`,
		"events":                   `"href":"/events/call-of-samuel/"`,
		"periods":                  `"href":"/periods/time-of-judges/"`,
		"bible/1-samuel/3":         `"name":"1 Samuel 3"`,
		"people/samuel":            `"name":"Samuel"`,
		"places/shiloh":            `"name":"Shiloh"`,
		"groups/levites":           `"name":"Levites"`,
		"events/call-of-samuel":    `"name":"Call of Samuel"`,
		"periods/time-of-judges":   `"name":"Time of Judges"`,
		"claims/samuel-was-twelve": `"name":"Samuel was twelve"`,
	}
	for page, text := range want {
		assert.Contains(t, files["src/data/"+page+".json"], text)
	}

	assert.JSONEq(t, `[{
		"name": "Shiloh",
		"coordinate_location": [32.05, 35.28],
		"href": "/places/shiloh/",
		"kind": "settlement",
		"view": {"zoom": 7.3}
	}]`, files["public/places.json"])
}

func TestRun_NoRelations(t *testing.T) {
	tests := map[string]fstest.MapFS{
		"missing": {},
		"empty":   {"relations.json": {}},
		"only {}": {"relations.json": {Data: []byte("{}\n")}},
	}

	for name, docs := range tests {
		t.Run(name, func(t *testing.T) {
			var stdout bytes.Buffer

			dir := t.TempDir()
			require.NoError(t, run(nil, &stdout, madeUp(), docs, dir))
			assert.Equal(t, "warning: docs/relations.json is missing or empty, so pages leave out what it lists\n"+
				dir+"/src/data: pages: 14\n"+dir+"/public/places.json: places: 1\n", stdout.String())
			assert.Contains(t, contents(t, dir), "src/data/people/samuel.json")
		})
	}
}

func TestRun_DeletedNote(t *testing.T) {
	dir := t.TempDir()
	byHand := filepath.Join(dir, "src", "pages", "index.astro")
	require.NoError(t, os.MkdirAll(filepath.Dir(byHand), 0o750))
	require.NoError(t, os.WriteFile(byHand, []byte("by hand"), 0o600))

	vault := madeUp()
	require.NoError(t, run(nil, &bytes.Buffer{}, vault, docsFolder, dir))
	require.Contains(t, contents(t, dir), "src/data/places/eden.json")

	delete(vault, "places/eden.md")
	require.NoError(t, run(nil, &bytes.Buffer{}, vault, docsFolder, dir))

	files := contents(t, dir)
	assert.NotContains(t, files, "src/data/places/eden.json")
	assert.Contains(t, files, "src/data/places/shiloh.json")
	assert.Equal(t, "by hand", files["src/pages/index.astro"])
}

func TestRun_Problems(t *testing.T) {
	tests := map[string]struct {
		samuel, relations string
		want              string
	}{
		"a bad note": {
			samuel: "Samuel\n",
			want:   "vault: loading notes: people/samuel.md",
		},
		"relations that aren't JSON": {
			relations: "{",
			want:      "docs/relations.json: loading relations: ",
		},
		"a child that isn't a link": {
			relations: `{"notes": {"eli": {"children": ["samuel"]}}}`,
			want:      `not a link: "samuel"`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, run(nil, &bytes.Buffer{}, madeUp(), docsFolder, dir))
			before := contents(t, dir)

			vault := madeUp()
			if test.samuel != "" {
				vault["people/samuel.md"].Data = []byte(test.samuel)
			}

			delete(vault, "places/eden.md")

			badDocs := fstest.MapFS{"relations.json": {Data: []byte(test.relations)}}

			var stdout bytes.Buffer

			require.ErrorContains(t, run(nil, &stdout, vault, badDocs, dir), test.want)
			assert.Empty(t, stdout.String())
			assert.Equal(t, before, contents(t, dir), "the old files are kept")
		})
	}
}

func TestRun_CannotReadRelations(t *testing.T) {
	dir := t.TempDir()
	vault := madeUp()
	require.NoError(t, run(nil, &bytes.Buffer{}, vault, docsFolder, dir))
	before := contents(t, dir)

	delete(vault, "places/eden.md")

	unreadable := fstest.MapFS{"relations.json": {Mode: fs.ModeDir}}
	require.ErrorContains(t, run(nil, nil, vault, unreadable, dir), "reading relations: ")
	assert.Equal(t, before, contents(t, dir), "the old files are kept")
}

func TestRun_CannotWrite(t *testing.T) {
	tests := map[string]struct {
		folder, want string // the folder is read-only
	}{
		"pages":  {folder: "src", want: ": create folder: "},
		"places": {folder: "public", want: "places.json: save: "},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.Mkdir(filepath.Join(dir, test.folder), 0o500))

			var stdout bytes.Buffer

			require.ErrorContains(t, run(nil, &stdout, madeUp(), docsFolder, dir), test.want)
			assert.Empty(t, stdout.String())
		})
	}

	require.ErrorContains(t, run(nil, nil, madeUp(), docsFolder, filepath.Join(t.TempDir(), "site")), "open folder: ")
}

func TestRun_Usage(t *testing.T) {
	require.ErrorIs(t, run([]string{"vault"}, nil, nil, nil, ""), errUsage)
}
