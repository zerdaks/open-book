package main

import (
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testdata = "../../internal/sources/testdata"

// excerpt reads the inconsistencies of the excerpts in testdata.
func excerpt(t *testing.T) io.Reader {
	t.Helper()

	f, err := os.Open(testdata + "/inconsistencies.yaml")
	require.NoError(t, err)
	t.Cleanup(func() { _ = f.Close() })

	return f
}

// import writes the chapter's brief from the downloaded sources and says what
// it found.
func TestImport(t *testing.T) {
	var stdout, stderr bytes.Buffer
	d := dirs{sources: testdata, briefs: filepath.Join(t.TempDir(), "briefs")}

	code := run([]string{"genesis-12"}, &stdout, &stderr, d, excerpt(t))

	require.Equal(t, exitOK, code, stderr.String())
	assert.Equal(t, d.briefs+"/genesis-12.md: 5 verses, 6 names, 3 Theographic records\n", stdout.String())

	data, err := fs.ReadFile(os.DirFS(d.briefs), "genesis-12.md")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(data), "# Genesis 12\n"))
}

// import says to fetch when the sources are missing, and rejects a chapter it
// cannot read.
func TestImport_Errors(t *testing.T) {
	for args, want := range map[string]string{
		"genesis-12": "run just fetch",
		"genesis":    "not a chapter",
		"genesis-13": "no verses",
	} {
		var stdout, stderr bytes.Buffer
		d := dirs{sources: testdata, briefs: t.TempDir()}

		if args == "genesis-12" {
			d.sources = t.TempDir()
		}

		code := run([]string{args}, &stdout, &stderr, d, excerpt(t))

		assert.Equal(t, exitError, code, args)
		assert.Contains(t, stderr.String(), want, args)
	}
}

// import stops when the inconsistencies cannot be read.
func TestImport_BrokenInconsistencies(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"genesis-12"}, &stdout, &stderr, dirs{sources: testdata, briefs: t.TempDir()},
		strings.NewReader("verses: ["))

	assert.Equal(t, exitError, code)
	assert.Contains(t, stderr.String(), "internal/sources/inconsistencies.yaml: inconsistencies")
}

// a missing chapter or extra arguments print the usage.
func TestImport_Usage(t *testing.T) {
	for _, args := range [][]string{{}, {"a", "b"}} {
		var stdout, stderr bytes.Buffer

		assert.Equal(t, exitError, run(args, &stdout, &stderr, dirs{}, nil), args)
		assert.Equal(t, usage+"\n", stderr.String(), args)
	}
}
