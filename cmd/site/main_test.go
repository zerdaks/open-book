package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/site"
)

const fixture = "../../internal/vault/testdata/vault"

// site replaces the Markdown in the pages folder with the pages generated from
// the vault, keeps files written by hand, and writes the list of places.
func TestSite(t *testing.T) {
	var stdout, stderr bytes.Buffer
	f := files{
		creditsFile: filepath.Join("..", "..", "CREDITS.md"),
		pagesDir:    filepath.Join(t.TempDir(), "pages"),
		placesFile:  filepath.Join(t.TempDir(), "public", "places.json"),
	}

	stale := filepath.Join(f.pagesDir, "people", "old.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(stale), 0o750))
	require.NoError(t, os.WriteFile(stale, []byte("old"), 0o600))

	byHand := filepath.Join(f.pagesDir, "sitemap.xml.ts")
	require.NoError(t, os.WriteFile(byHand, []byte("by hand"), 0o600))

	code := run([]string{fixture}, &stdout, &stderr, f)

	assert.Equal(t, exitOK, code)
	assert.Empty(t, stderr.String())
	assert.Equal(t, f.pagesDir+": 19 pages from 12 notes\n"+f.placesFile+": 1 place\n", stdout.String())
	assert.NoFileExists(t, stale)
	assert.FileExists(t, byHand)

	for _, page := range []string{"index.md", "credits.md", "bible/genesis/12.md", "people/index.md"} {
		assert.FileExists(t, filepath.Join(f.pagesDir, page))
	}

	data, err := os.ReadFile(f.placesFile)
	require.NoError(t, err)

	var places []site.Place
	require.NoError(t, json.Unmarshal(data, &places))
	require.Len(t, places, 1)
	assert.Equal(t, "/places/haran-city/", places[0].Href)
}

// site stops with an error when it cannot read the credits.
func TestSite_NoCredits(t *testing.T) {
	var stdout, stderr bytes.Buffer
	f := files{
		creditsFile: filepath.Join(t.TempDir(), "CREDITS.md"),
		pagesDir:    filepath.Join(t.TempDir(), "pages"),
		placesFile:  filepath.Join(t.TempDir(), "places.json"),
	}

	code := run([]string{fixture}, &stdout, &stderr, f)

	assert.Equal(t, exitError, code)
	assert.Empty(t, stdout.String())
	assert.Contains(t, stderr.String(), "CREDITS.md")
	assert.NoDirExists(t, f.pagesDir)
	assert.NoFileExists(t, f.placesFile)
}

// more than one argument prints the usage.
func TestSite_Usage(t *testing.T) {
	var stdout, stderr bytes.Buffer

	assert.Equal(t, exitError, run([]string{"a", "b"}, &stdout, &stderr, files{}))
	assert.Equal(t, usage+"\n", stderr.String())
}
