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

	"github.com/zerdaks/open-book/internal/vault"
)

const testdata = "../../internal/sources/testdata"

// excerpt reads the inconsistencies of the excerpts in testdata.
func excerpt(t *testing.T) io.Reader {
	t.Helper()

	data, err := os.ReadFile(testdata + "/inconsistencies.yaml")
	require.NoError(t, err)

	return bytes.NewReader(data)
}

// write writes the chapter's notes into the vault, lists what is undecided,
// and changes nothing the second time.
func TestWrite(t *testing.T) {
	var stdout, stderr bytes.Buffer
	d := dirs{sources: testdata, decisions: t.TempDir(), vault: t.TempDir()}

	old := filepath.Join(d.vault, "people", "abraham.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(old), 0o750))
	require.NoError(t, os.WriteFile(old, []byte("---\ntipnr_id: Abraham@Gen.11.26-1Pe\n---\n\nBody.\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(d.decisions, "genesis-12.yaml"),
		[]byte("people:\n  Abraham: {tipnr_id: Abraham@Gen.11.26-1Pe}\nlinks:\n  1: [Abram: Abraham]\n"), 0o600))

	code := run([]string{"genesis-12"}, &stdout, &stderr, d, excerpt(t))

	assert.Equal(t, exitProblems, code)
	assert.Empty(t, stderr.String())
	assert.Contains(t, stdout.String(), "genesis-12: verse 4: TIPNR records \"Haran\", Haran@Gen.11.31-Act\n")
	assert.Contains(t, stdout.String(), "blank: people: date_of_birth: Abraham\n")
	assert.Contains(t, stdout.String(), d.vault+": 2 notes written, 0 unchanged, ")
	assert.FileExists(t, filepath.Join(d.vault, "bible", "genesis", "genesis-12.md"))
	abraham, err := fs.ReadFile(os.DirFS(d.vault), "people/abraham.md")
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(string(abraham), "\n---\n\nBody.\n"))

	stdout.Reset()
	run([]string{"genesis-12"}, &stdout, &stderr, d, excerpt(t))
	assert.Contains(t, stdout.String(), d.vault+": 0 notes written, 2 unchanged, ")

	notes, err := vault.ReadVault(os.DirFS(d.vault))
	require.NoError(t, err)
	assert.Empty(t, vault.Check(notes))
}

// write changes nothing when a decision cannot be followed.
// write lists a place ID a decision repeats, without changing the exit code.
func TestWrite_Linked(t *testing.T) {
	var stdout, stderr bytes.Buffer
	d := dirs{sources: testdata, decisions: t.TempDir(), vault: t.TempDir()}

	require.NoError(t, os.WriteFile(filepath.Join(d.decisions, "genesis-12.yaml"),
		[]byte("places:\n  Haran (city): {theographic_id: recyuzIRhPm1IFEu0, openbible: a6d9af3}\n"), 0o600))

	code := run([]string{"genesis-12"}, &stdout, &stderr, d, excerpt(t))

	assert.Equal(t, exitProblems, code, "what no decision covers is still listed")
	assert.Empty(t, stderr.String())
	assert.Contains(t, stdout.String(), "linked: Haran (city): openbible: a6d9af3 is linked already: remove it\n")
}

func TestWrite_Error(t *testing.T) {
	var stdout, stderr bytes.Buffer
	d := dirs{sources: testdata, decisions: t.TempDir(), vault: t.TempDir()}

	code := run([]string{"genesis-12"}, &stdout, &stderr, d, excerpt(t))

	assert.Equal(t, exitError, code)
	assert.Empty(t, stdout.String())
	assert.Contains(t, stderr.String(), "genesis-12 has no decisions file")
	assert.NoDirExists(t, filepath.Join(d.vault, "bible"))
}

// a missing chapter or extra arguments print the usage.
func TestWrite_Usage(t *testing.T) {
	for _, args := range [][]string{{}, {"a", "b"}} {
		var stdout, stderr bytes.Buffer

		assert.Equal(t, exitError, run(args, &stdout, &stderr, dirs{}, nil), args)
		assert.Equal(t, usage+"\n", stderr.String(), args)
	}
}
