package main

import (
	"bytes"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// serve returns the address of a server with /good, /cut-off, which ends
// early, and nothing else.
func serve(t *testing.T) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/good":
			_, _ = w.Write([]byte("new"))
		case "/cut-off":
			w.Header().Set("Content-Length", "100")
			_, _ = w.Write([]byte("new"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	return server.URL
}

// contents returns what each file in dir holds, by name.
func contents(t *testing.T, dir string) map[string]string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	got := map[string]string{}

	for _, entry := range entries {
		data, err := fs.ReadFile(os.DirFS(dir), entry.Name())
		require.NoError(t, err)

		got[entry.Name()] = string(data)
	}

	return got
}

func TestRun(t *testing.T) {
	url := serve(t)
	dir := filepath.Join(t.TempDir(), "tmp", "sources")

	for range 2 { // into a new folder, then over the old files
		var stdout bytes.Buffer

		require.NoError(t, run(t.Context(), nil, &stdout, dir, []file{{"a.txt", url + "/good"}, {"b.txt", url + "/good"}}))
		assert.Equal(t, dir+"/a.txt\n"+dir+"/b.txt\n", stdout.String())
		assert.Equal(t, map[string]string{"a.txt": "new", "b.txt": "new"}, contents(t, dir))
	}
}

func TestRun_Usage(t *testing.T) {
	require.ErrorIs(t, run(t.Context(), []string{"tmp"}, nil, "", nil), errUsage)
}

func TestRun_FailedDownload(t *testing.T) {
	tests := map[string]struct {
		path, want string
	}{
		"missing": {path: "/missing", want: "b.txt: download: 404 Not Found from "},
		"cut off": {path: "/cut-off", want: "b.txt: download: unexpected EOF"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			url := serve(t)
			dir := t.TempDir()

			for _, old := range []string{"a.txt", "b.txt", "c.txt"} {
				require.NoError(t, os.WriteFile(filepath.Join(dir, old), []byte("old"), 0o600))
			}

			err := run(t.Context(), nil, &bytes.Buffer{}, dir,
				[]file{{"a.txt", url + "/good"}, {"b.txt", url + test.path}, {"c.txt", url + "/good"}})

			require.ErrorContains(t, err, test.want)
			assert.Equal(t, map[string]string{"a.txt": "new", "b.txt": "old", "c.txt": "old"}, contents(t, dir))
		})
	}
}
