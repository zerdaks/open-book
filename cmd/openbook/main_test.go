package main

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/site"
	"github.com/zerdaks/open-book/internal/sources"
)

// testEnv returns an environment that reads folders from disk, writes to
// buffers, and downloads nothing.
func testEnv(t *testing.T) (env, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	excerpt, err := os.ReadFile("../../internal/sources/testdata/inconsistencies.yaml")
	require.NoError(t, err)

	return env{
		stdout: &stdout,
		stderr: &stderr,
		open:   os.DirFS,
		client: http.DefaultClient,
		now:    func() time.Time { return time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC) },

		// The excerpts in internal/sources/testdata need their own.
		inconsistencies: func() io.Reader { return bytes.NewReader(excerpt) },
	}, &stdout, &stderr
}

// onlyFS returns an open function that always opens fsys.
func onlyFS(fsys fs.FS) func(string) fs.FS {
	return func(string) fs.FS { return fsys }
}

// check passes on the fixture vault and says how many notes it read.
func TestCheck_Passes(t *testing.T) {
	e, stdout, stderr := testEnv(t)

	code := run(t.Context(), []string{"check", "../../internal/vault/testdata/vault"}, e)

	assert.Equal(t, exitOK, code)
	assert.Equal(t, "../../internal/vault/testdata/vault: 12 notes, no problems\n", stdout.String())
	assert.Empty(t, stderr.String())
}

// check prints each problem with the vault's folder, and exits 1.
func TestCheck_Problems(t *testing.T) {
	e, stdout, _ := testEnv(t)
	e.open = onlyFS(fstest.MapFS{"people/lot.md": {Data: []byte("---\naliases:\n  - Lot\n---\n")}})

	code := run(t.Context(), []string{"check"}, e)

	assert.Equal(t, exitProblems, code)
	assert.Equal(t, `vault/people/lot.md: missing required property "instance_of"
vault/people/lot.md: missing required property "sources"
vault: 1 note, 2 problems
`, stdout.String())
}

// a note that cannot be read stops check with an error.
func TestCheck_UnreadableNote(t *testing.T) {
	e, stdout, stderr := testEnv(t)
	e.open = onlyFS(fstest.MapFS{"people/lot.md": {Data: []byte("no front matter\n")}})

	code := run(t.Context(), []string{"check"}, e)

	assert.Equal(t, exitError, code)
	assert.Empty(t, stdout.String())
	assert.Equal(t, "openbook: reading vault: people/lot.md: no front matter\n", stderr.String())
}

// fetch downloads every file, prints its checksum, and writes the manifest.
func TestFetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("contents"))
	}))
	t.Cleanup(server.Close)

	e, stdout, stderr := testEnv(t)
	e.client = server.Client()
	e.files = []sources.File{
		{Source: "A", Name: "a.txt", URL: server.URL + "/a"},
		{Source: "B", Name: "b.txt", URL: server.URL + "/b"},
	}
	dir := t.TempDir()

	code := run(t.Context(), []string{"fetch", dir}, e)

	assert.Equal(t, exitOK, code, stderr.String())
	assert.Contains(t, stdout.String(), dir+"/a.txt  sha256 ")
	assert.Contains(t, stdout.String(), dir+": 2 files, recorded in manifest.json\n")

	data, err := fs.ReadFile(os.DirFS(dir), sources.ManifestName)
	require.NoError(t, err)

	var records []sources.Record
	require.NoError(t, json.Unmarshal(data, &records))
	require.Len(t, records, 2)
	assert.Equal(t, "b.txt", records[1].Name)
	assert.Equal(t, "2026-12-11", records[1].Downloaded)
}

// fetch stops at a failed download and leaves the manifest alone.
func TestFetch_Failure(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)

	e, _, stderr := testEnv(t)
	e.client = server.Client()
	e.files = []sources.File{{Source: "A", Name: "a.txt", URL: server.URL + "/a"}}
	dir := t.TempDir()

	code := run(t.Context(), []string{"fetch", dir}, e)

	assert.Equal(t, exitError, code)
	assert.Contains(t, stderr.String(), "a.txt: unexpected HTTP status 404")
	assert.Contains(t, stderr.String(), "manifest.json was not updated; run fetch again")

	_, err := fs.Stat(os.DirFS(dir), sources.ManifestName)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

// import writes the chapter's brief from the downloaded sources and says what
// it found.
func TestImport(t *testing.T) {
	e, stdout, stderr := testEnv(t)
	e.sourcesDir = "../../internal/sources/testdata"
	e.briefsDir = filepath.Join(t.TempDir(), "briefs")

	code := run(t.Context(), []string{"import", "genesis-12"}, e)

	require.Equal(t, exitOK, code, stderr.String())
	assert.Equal(t, e.briefsDir+"/genesis-12.md: 5 verses, 6 names, 3 Theographic records\n",
		stdout.String())

	data, err := fs.ReadFile(os.DirFS(e.briefsDir), "genesis-12.md")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(data), "# Genesis 12\n"))
}

// import says to fetch when the sources are missing, and rejects a chapter it
// cannot read.
func TestImport_Errors(t *testing.T) {
	for args, want := range map[string]string{
		"genesis-12": "run openbook fetch",
		"genesis":    "not a chapter",
		"genesis-13": "no verses",
	} {
		e, _, stderr := testEnv(t)
		e.sourcesDir = "../../internal/sources/testdata"
		e.briefsDir = t.TempDir()

		if args == "genesis-12" {
			e.sourcesDir = t.TempDir()
		}

		code := run(t.Context(), []string{"import", args}, e)

		assert.Equal(t, exitError, code, args)
		assert.Contains(t, stderr.String(), want, args)
	}
}

// import stops when the inconsistencies cannot be read.
func TestImport_BrokenInconsistencies(t *testing.T) {
	e, _, stderr := testEnv(t)
	e.sourcesDir = "../../internal/sources/testdata"
	e.briefsDir = t.TempDir()
	e.inconsistencies = func() io.Reader { return strings.NewReader("verses: [") }

	code := run(t.Context(), []string{"import", "genesis-12"}, e)

	assert.Equal(t, exitError, code)
	assert.Contains(t, stderr.String(), "cmd/openbook/inconsistencies.yaml: inconsistencies")
}

// write writes the chapter's notes into the vault, lists what is undecided,
// and changes nothing the second time.
func TestWrite(t *testing.T) {
	e, stdout, stderr := testEnv(t)
	e.sourcesDir = "../../internal/sources/testdata"
	e.decisionsDir = t.TempDir()
	e.vaultDir = t.TempDir()

	old := filepath.Join(e.vaultDir, "people", "abraham.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(old), 0o750))
	require.NoError(t, os.WriteFile(old, []byte("---\ntipnr_id: Abraham@Gen.11.26-1Pe\n---\n\nBody.\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(e.decisionsDir, "genesis-12.yaml"),
		[]byte("people:\n  Abraham: {tipnr: Abraham@Gen.11.26-1Pe}\nverses:\n  1: [Abram: Abraham]\n"), 0o600))

	code := run(t.Context(), []string{"write", "genesis-12"}, e)

	assert.Equal(t, exitProblems, code)
	assert.Empty(t, stderr.String())
	assert.Contains(t, stdout.String(), "genesis-12: verse 4: TIPNR records \"Haran\", Haran@Gen.11.31-Act\n")
	assert.Contains(t, stdout.String(), "blank: people: date_of_birth: Abraham\n")
	assert.Contains(t, stdout.String(), e.vaultDir+": 2 notes written, 0 unchanged, ")
	assert.FileExists(t, filepath.Join(e.vaultDir, "bible", "genesis", "genesis-12.md"))
	abraham, err := fs.ReadFile(os.DirFS(e.vaultDir), "people/abraham.md")
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(string(abraham), "\n---\n\nBody.\n"))

	stdout.Reset()
	run(t.Context(), []string{"write", "genesis-12"}, e)
	assert.Contains(t, stdout.String(), e.vaultDir+": 0 notes written, 2 unchanged, ")

	stdout.Reset()
	assert.Equal(t, exitOK, run(t.Context(), []string{"check", e.vaultDir}, e), stdout.String())
}

// write changes nothing when a decision cannot be followed.
func TestWrite_Error(t *testing.T) {
	e, stdout, stderr := testEnv(t)
	e.sourcesDir = "../../internal/sources/testdata"
	e.decisionsDir = t.TempDir()
	e.vaultDir = t.TempDir()

	code := run(t.Context(), []string{"write", "genesis-12"}, e)

	assert.Equal(t, exitError, code)
	assert.Empty(t, stdout.String())
	assert.Contains(t, stderr.String(), "genesis-12 has no decisions file")
	assert.NoDirExists(t, filepath.Join(e.vaultDir, "bible"))
}

// missing or unknown commands, and extra arguments, print the usage.
func TestRun_Usage(t *testing.T) {
	for _, args := range [][]string{{}, {"publish"}, {"check", "a", "b"}, {"fetch", "a", "b"}, {"import"}, {"import", "a", "b"}, {"write"}} {
		e, _, stderr := testEnv(t)

		code := run(t.Context(), args, e)

		assert.Equal(t, exitError, code, args)
		assert.Contains(t, stderr.String(), usage, args)
	}
}

// site replaces the Markdown in the pages folder with the pages generated from
// the vault, keeps files written by hand, and writes the list of places.
func TestSite(t *testing.T) {
	e, stdout, stderr := testEnv(t)
	e.creditsFile = "../../CREDITS.md"
	e.pagesDir = filepath.Join(t.TempDir(), "pages")
	e.placesFile = filepath.Join(t.TempDir(), "public", "places.json")

	stale := filepath.Join(e.pagesDir, "people", "old.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(stale), 0o750))
	require.NoError(t, os.WriteFile(stale, []byte("old"), 0o600))

	byHand := filepath.Join(e.pagesDir, "sitemap.xml.ts")
	require.NoError(t, os.WriteFile(byHand, []byte("by hand"), 0o600))

	code := run(t.Context(), []string{"site", "../../internal/vault/testdata/vault"}, e)

	assert.Equal(t, exitOK, code)
	assert.Empty(t, stderr.String())
	assert.Equal(t, e.pagesDir+": 19 pages from 12 notes\n"+e.placesFile+": 1 place\n", stdout.String())
	assert.NoFileExists(t, stale)
	assert.FileExists(t, byHand)

	for _, page := range []string{"index.md", "credits.md", "bible/genesis/12.md", "people/index.md"} {
		assert.FileExists(t, filepath.Join(e.pagesDir, page))
	}

	data, err := os.ReadFile(e.placesFile)
	require.NoError(t, err)

	var places []site.Place
	require.NoError(t, json.Unmarshal(data, &places))
	require.Len(t, places, 1)
	assert.Equal(t, "/places/haran-city/", places[0].Href)
}

// site stops with an error when it cannot read the credits.
func TestSite_NoCredits(t *testing.T) {
	e, stdout, stderr := testEnv(t)
	e.creditsFile = filepath.Join(t.TempDir(), "CREDITS.md")
	e.pagesDir = filepath.Join(t.TempDir(), "pages")
	e.placesFile = filepath.Join(t.TempDir(), "places.json")

	code := run(t.Context(), []string{"site", "../../internal/vault/testdata/vault"}, e)

	assert.Equal(t, exitError, code)
	assert.Empty(t, stdout.String())
	assert.Contains(t, stderr.String(), "CREDITS.md")
	assert.NoDirExists(t, e.pagesDir)
	assert.NoFileExists(t, e.placesFile)
}

// the inconsistencies built into the command can be read.
func TestInconsistenciesFile(t *testing.T) {
	_, err := sources.ReadInconsistencies(strings.NewReader(inconsistenciesYAML))
	assert.NoError(t, err)
}
