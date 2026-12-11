package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/sources"
)

// testEnv returns an environment that reads folders from disk, writes to
// buffers, and downloads nothing.
func testEnv(t *testing.T) (env, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()

	var stdout, stderr bytes.Buffer

	return env{
		stdout: &stdout,
		stderr: &stderr,
		open:   os.DirFS,
		client: http.DefaultClient,
		now:    func() time.Time { return time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC) },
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

// missing or unknown commands, and extra arguments, print the usage.
func TestRun_Usage(t *testing.T) {
	for _, args := range [][]string{{}, {"publish"}, {"check", "a", "b"}, {"fetch", "a", "b"}} {
		e, _, stderr := testEnv(t)

		code := run(t.Context(), args, e)

		assert.Equal(t, exitError, code, args)
		assert.Contains(t, stderr.String(), usage, args)
	}
}
