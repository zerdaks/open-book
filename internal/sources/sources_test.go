package sources

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var day = time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)

// serve returns a server that answers every request with body, or with a 404
// for /missing.
func serve(t *testing.T, body string) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)

			return
		}

		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	return server
}

// a download is saved under its name and recorded with its day and checksum.
func TestFetch(t *testing.T) {
	server := serve(t, "Genesis 1:1\tIn the beginning\n")
	dir := t.TempDir()
	f := File{Source: "Berean Standard Bible", Name: "bsb.txt", URL: server.URL + "/bsb.txt"}

	record, err := Fetch(t.Context(), server.Client(), f, dir, day)
	require.NoError(t, err)

	sum := sha256.Sum256([]byte("Genesis 1:1\tIn the beginning\n"))
	assert.Equal(t, Record{File: f, Downloaded: "2026-12-11", SHA256: hex.EncodeToString(sum[:])}, record)

	contents, err := fs.ReadFile(os.DirFS(dir), "bsb.txt")
	require.NoError(t, err)
	assert.Equal(t, "Genesis 1:1\tIn the beginning\n", string(contents))

	assertReadableByAll(t, dir, "bsb.txt")
}

// assertReadableByAll checks the file can be read by anyone, like any download.
func assertReadableByAll(t *testing.T, dir, name string) {
	t.Helper()

	info, err := fs.Stat(os.DirFS(dir), name)
	require.NoError(t, err)
	assert.Equal(t, fs.FileMode(0o644), info.Mode().Perm())
}

// downloading an unchanged file again records the same checksum and leaves no
// partial files behind.
func TestFetch_SameChecksumWhenUnchanged(t *testing.T) {
	server := serve(t, "unchanged")
	dir := t.TempDir()
	f := File{Name: "a.txt", URL: server.URL + "/a.txt"}

	first, err := Fetch(t.Context(), server.Client(), f, dir, day)
	require.NoError(t, err)

	second, err := Fetch(t.Context(), server.Client(), f, dir, day.AddDate(0, 0, 1))
	require.NoError(t, err)

	assert.Equal(t, first.SHA256, second.SHA256)
	assert.Equal(t, "2026-12-12", second.Downloaded)

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
}

// a failed download is an error and keeps the earlier copy.
func TestFetch_FailureKeepsEarlierCopy(t *testing.T) {
	server := serve(t, "new")
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("old"), 0o600))

	_, err := Fetch(t.Context(), server.Client(), File{Name: "a.txt", URL: server.URL + "/missing"}, dir, day)
	require.ErrorIs(t, err, errStatus)
	assert.Contains(t, err.Error(), "a.txt: unexpected HTTP status 404")

	contents, err := fs.ReadFile(os.DirFS(dir), "a.txt")
	require.NoError(t, err)
	assert.Equal(t, "old", string(contents))
}

// the manifest lists every record as JSON.
func TestWriteManifest(t *testing.T) {
	dir := t.TempDir()
	records := []Record{{
		File:       File{Source: "TIPNR", Name: "tipnr.txt", URL: "https://example.com/tipnr.txt"},
		Downloaded: "2026-12-11",
		SHA256:     "abc",
	}}

	require.NoError(t, os.WriteFile(filepath.Join(dir, ManifestName), nil, 0o600)) // an earlier, private manifest
	require.NoError(t, WriteManifest(dir, records))

	data, err := fs.ReadFile(os.DirFS(dir), ManifestName)
	require.NoError(t, err)

	var got []Record
	require.NoError(t, json.Unmarshal(data, &got))
	assert.Equal(t, records, got)

	assertReadableByAll(t, dir, ManifestName)
}

// every source file has a unique name and an https address.
func TestFiles(t *testing.T) {
	names := map[string]bool{}

	for _, f := range Files {
		assert.False(t, names[f.Name], f.Name)
		names[f.Name] = true
		assert.Contains(t, f.URL, "https://", f.Name)
		assert.NotEmpty(t, f.Source, f.Name)
	}
}
