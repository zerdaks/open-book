package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/vault"
)

// imported returns folders with Genesis 10 imported: its chapter note, Canaan
// and three places, and their decisions.
func imported(t *testing.T) dirs {
	t.Helper()

	d := dirs{decisions: t.TempDir(), borders: t.TempDir(), vault: t.TempDir()}

	verses := make([]string, 0, 21)
	for v := 1; v <= 21; v++ {
		verses = append(verses, fmt.Sprintf("%d Verse. ^v%d", v, v))
	}

	files := map[string]string{
		"bible/genesis/genesis-10.md": "---\naliases:\n  - Genesis 10\n---\n" + strings.Join(verses, "\n\n") + "\n",
	}

	var decisions strings.Builder

	decisions.WriteString("places:\n")

	for _, place := range []string{"Canaan", "Sidon", "Gerar", "Gaza"} {
		files["places/"+strings.ToLower(place)+".md"] = "---\naliases:\n  - " + place + "\ninstance_of: place\nsources:\n  - TIPNR\n---\n"
		decisions.WriteString("  " + place + ": {tipnr_id: " + place + "@Gen.10.19-Act}\n")
	}

	for name, contents := range files {
		require.NoError(t, os.MkdirAll(filepath.Join(d.vault, filepath.Dir(name)), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(d.vault, name), []byte(contents), 0o600))
	}

	require.NoError(t, os.WriteFile(filepath.Join(d.decisions, "genesis-10.yaml"), []byte(decisions.String()), 0o600))

	return d
}

// writeFile writes Genesis 10's borders file.
func writeFile(t *testing.T, d dirs, contents string) {
	t.Helper()

	require.NoError(t, os.WriteFile(filepath.Join(d.borders, "genesis-10.yaml"), []byte(contents), 0o600))
}

// runOn runs the command on Genesis 10.
func runOn(d dirs) (int, string, string) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"genesis-10"}, &stdout, &stderr, d)

	return code, stdout.String(), stderr.String()
}

// it writes a chapter's border notes, which the check accepts, leaves them on
// a re-run, and removes one the file no longer lists.
func TestRun(t *testing.T) {
	d := imported(t)
	writeFile(t, d, "Canaan:\n  - verses: [19]\n    border_places: [Sidon, Gerar, Gaza]\n")

	code, stdout, stderr := runOn(d)
	assert.Equal(t, exitOK, code, stderr)
	assert.Equal(t, d.vault+": 1 written, 0 unchanged, 0 removed\n", stdout)

	notes, err := vault.ReadVault(os.DirFS(d.vault))
	require.NoError(t, err)
	assert.Empty(t, vault.Check(notes))

	_, stdout, _ = runOn(d)
	assert.Equal(t, d.vault+": 0 written, 1 unchanged, 0 removed\n", stdout)

	writeFile(t, d, "Canaan:\n  - verses: [20]\n    border_places: [Gaza, Gerar, Sidon]\n")

	_, stdout, _ = runOn(d)
	assert.Equal(t, d.vault+": 1 written, 0 unchanged, 1 removed\n", stdout)
	assert.NoFileExists(t, filepath.Join(d.vault, "borders", "canaan-genesis-10-19.md"))
	assert.FileExists(t, filepath.Join(d.vault, "borders", "canaan-genesis-10-20.md"))
}

// it lists the problems in a borders file, exits 1 and writes nothing.
func TestRun_Problems(t *testing.T) {
	d := imported(t)
	writeFile(t, d, "Canaan:\n  - verses: [19]\n    border_places: [Sidon, Lasha, Zoar]\n")

	code, stdout, stderr := runOn(d)
	assert.Equal(t, exitProblems, code)
	assert.Empty(t, stderr)
	assert.Equal(t, `genesis-10: Canaan, description 1: no decisions file decides a place named "Lasha"
genesis-10: Canaan, description 1: no decisions file decides a place named "Zoar"
genesis-10: 2 problems, nothing written
`, stdout)
	assert.NoDirExists(t, filepath.Join(d.vault, "borders"))
}

// it exits 2 and writes nothing for a chapter without a borders file or not
// imported, or without one argument.
func TestRun_Errors(t *testing.T) {
	d := imported(t)

	code, _, stderr := runOn(d)
	assert.Equal(t, exitError, code)
	assert.Contains(t, stderr, "genesis-10.yaml")

	writeFile(t, d, "Canaan:\n  - verses: [19]\n    border_places: [Sidon, Gerar, Gaza]\n")
	require.NoError(t, os.Remove(filepath.Join(d.vault, "bible", "genesis", "genesis-10.md")))

	code, stdout, stderr := runOn(d)
	assert.Equal(t, exitError, code)
	assert.Contains(t, stderr, "genesis-10 has no chapter note in "+d.vault+": import it first")
	assert.Empty(t, stdout)
	assert.NoDirExists(t, filepath.Join(d.vault, "borders"))

	var out bytes.Buffer
	assert.Equal(t, exitError, run(nil, &out, &out, d))
	assert.Equal(t, "usage: borders <chapter>\n", out.String())
}
