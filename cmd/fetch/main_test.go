package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/library"
)

// testWeb downloads from server at a fixed time.
func testWeb(server *httptest.Server, files ...library.File) web {
	return web{
		client: server.Client(),
		now:    func() time.Time { return time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC) },
		files:  files,
	}
}

// fetch downloads every file, prints its checksum, and writes the manifest.
func TestFetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("contents"))
	}))
	t.Cleanup(server.Close)

	var stdout, stderr bytes.Buffer
	dir := t.TempDir()

	code := run(t.Context(), []string{dir}, &stdout, &stderr, testWeb(server,
		library.File{Source: "A", Name: "a.txt", URL: server.URL + "/a"},
		library.File{Source: "B", Name: "b.txt", URL: server.URL + "/b"}))

	assert.Equal(t, exitOK, code, stderr.String())
	assert.Contains(t, stdout.String(), dir+"/a.txt  sha256 ")
	assert.Contains(t, stdout.String(), dir+": 2 files, recorded in manifest.json\n")

	data, err := fs.ReadFile(os.DirFS(dir), library.ManifestName)
	require.NoError(t, err)

	var records []library.Record
	require.NoError(t, json.Unmarshal(data, &records))
	require.Len(t, records, 2)
	assert.Equal(t, "b.txt", records[1].Name)
	assert.Equal(t, "2026-12-11", records[1].Downloaded)
}

// fetch stops at a failed download and leaves the manifest alone.
func TestFetch_Failure(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)

	var stdout, stderr bytes.Buffer
	dir := t.TempDir()

	code := run(t.Context(), []string{dir}, &stdout, &stderr,
		testWeb(server, library.File{Source: "A", Name: "a.txt", URL: server.URL + "/a"}))

	assert.Equal(t, exitError, code)
	assert.Contains(t, stderr.String(), "a.txt: unexpected HTTP status 404")
	assert.Contains(t, stderr.String(), "manifest.json was not updated; run fetch again")

	_, err := fs.Stat(os.DirFS(dir), library.ManifestName)
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

// more than one argument prints the usage.
func TestFetch_Usage(t *testing.T) {
	var stdout, stderr bytes.Buffer

	assert.Equal(t, exitError, run(t.Context(), []string{"a", "b"}, &stdout, &stderr, web{}))
	assert.Equal(t, usage+"\n", stderr.String())
}
