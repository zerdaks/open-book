package main

import (
	"bytes"
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

func runOpenbook(args []string, open func(string) fs.FS) (int, string, string) {
	var stdout, stderr bytes.Buffer

	code := run(args, &stdout, &stderr, open)

	return code, stdout.String(), stderr.String()
}

// check passes on the fixture vault and says how many notes it read.
func TestCheck_Passes(t *testing.T) {
	code, stdout, stderr := runOpenbook([]string{"check", "../../internal/vault/testdata/vault"}, os.DirFS)

	assert.Equal(t, exitOK, code)
	assert.Equal(t, "../../internal/vault/testdata/vault: 12 notes, no problems\n", stdout)
	assert.Empty(t, stderr)
}

// check prints each problem with the vault's folder, and exits 1.
func TestCheck_Problems(t *testing.T) {
	open := func(string) fs.FS {
		return fstest.MapFS{"people/lot.md": {Data: []byte("---\naliases:\n  - Lot\n---\n")}}
	}

	code, stdout, _ := runOpenbook([]string{"check"}, open)

	assert.Equal(t, exitProblems, code)
	assert.Equal(t, `vault/people/lot.md: missing required property "instance_of"
vault/people/lot.md: missing required property "sources"
vault: 1 note, 2 problems
`, stdout)
}

// a note that cannot be read stops check with an error.
func TestCheck_UnreadableNote(t *testing.T) {
	open := func(string) fs.FS {
		return fstest.MapFS{"people/lot.md": {Data: []byte("no front matter\n")}}
	}

	code, stdout, stderr := runOpenbook([]string{"check"}, open)

	assert.Equal(t, exitError, code)
	assert.Empty(t, stdout)
	assert.Equal(t, "openbook: reading vault: people/lot.md: no front matter\n", stderr)
}

// missing or unknown commands, and extra arguments, print the usage.
func TestRun_Usage(t *testing.T) {
	for _, args := range [][]string{{}, {"publish"}, {"check", "a", "b"}} {
		code, _, stderr := runOpenbook(args, os.DirFS)

		assert.Equal(t, exitError, code, args)
		assert.Contains(t, stderr, usage, args)
	}
}
