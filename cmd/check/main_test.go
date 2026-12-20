package main

import (
	"bytes"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

// only returns an open function that always opens fsys.
func only(fsys fs.FS) func(string) fs.FS {
	return func(string) fs.FS { return fsys }
}

// check passes on the fixture vault and says how many notes it read.
func TestCheck_Passes(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"../../internal/vault/testdata/vault"}, &stdout, &stderr, os.DirFS)

	assert.Equal(t, exitOK, code)
	assert.Equal(t, "../../internal/vault/testdata/vault: 12 notes, no problems\n", stdout.String())
	assert.Empty(t, stderr.String())
}

// check prints each problem with the vault's folder, and exits 1.
func TestCheck_Problems(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(nil, &stdout, &stderr,
		only(fstest.MapFS{"people/lot.md": {Data: []byte("---\naliases:\n  - Lot\n---\n")}}))

	assert.Equal(t, exitProblems, code)
	assert.Equal(t, `vault/people/lot.md: missing required property "instance_of"
vault/people/lot.md: missing required property "sources"
vault: 1 note, 2 problems
`, stdout.String())
}

// a note that cannot be read stops check with an error.
func TestCheck_UnreadableNote(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run(nil, &stdout, &stderr, only(fstest.MapFS{"people/lot.md": {Data: []byte("no front matter\n")}}))

	assert.Equal(t, exitError, code)
	assert.Empty(t, stdout.String())
	assert.Equal(t, "check: reading vault: people/lot.md: no front matter\n", stderr.String())
}

// more than one argument prints the usage.
func TestCheck_Usage(t *testing.T) {
	var stdout, stderr bytes.Buffer

	assert.Equal(t, exitError, run([]string{"a", "b"}, &stdout, &stderr, os.DirFS))
	assert.Equal(t, usage+"\n", stderr.String())
}
