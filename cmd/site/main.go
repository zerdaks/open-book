// Command site writes the reading site's pages from vault, which defaults to
// "vault", and from CREDITS.md, into site/src/pages as plain Markdown.
//
// Usage:
//
//	site [vault]
//
// It first removes every Markdown file in that folder, since they are all
// generated, and leaves other files alone. It also writes
// site/public/places.json, the places the site's maps draw. It exits 2 if it
// cannot.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/zerdaks/open-book/internal/site"
	"github.com/zerdaks/open-book/internal/vault"
)

// Exit codes, shared with the other commands.
const (
	exitOK    = 0
	exitError = 2
)

const usage = "usage: site [vault]"

// files are what site reads and writes besides the vault.
type files struct {
	creditsFile, pagesDir string
	// placesFile is served as is, as /places.json.
	placesFile string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, files{
		creditsFile: "CREDITS.md",
		pagesDir:    "site/src/pages",
		placesFile:  "site/public/places.json",
	}))
}

// run writes the pages and places, and returns the exit code.
func run(args []string, stdout, stderr io.Writer, f files) int {
	if len(args) > 1 {
		printf(stderr, "%s\n", usage)

		return exitError
	}

	dir := "vault"
	if len(args) == 1 {
		dir = args[0]
	}

	pages, places, notes, err := generate(dir, f.creditsFile)
	if err == nil {
		err = writePages(f.pagesDir, pages)
	}

	if err == nil {
		err = writePlaces(f.placesFile, places)
	}

	if err != nil {
		printf(stderr, "site: %v\n", err)

		return exitError
	}

	printf(stdout, "%s: %s from %s\n", f.pagesDir, count(len(pages), "page"), count(notes, "note"))
	printf(stdout, "%s: %s\n", f.placesFile, count(len(places), "place"))

	return exitOK
}

// generate works out the pages and places, and counts the notes.
func generate(dir, credits string) ([]site.Page, []site.Place, int, error) {
	notes, err := vault.ReadVault(os.DirFS(dir))
	if err != nil {
		return nil, nil, 0, err
	}

	text, err := os.ReadFile(credits) //nolint:gosec // the path is main's, not a user's
	if err != nil {
		return nil, nil, 0, err //nolint:wrapcheck // the error names the file
	}

	pages, err := site.Pages(notes, string(text))
	if err != nil {
		return nil, nil, 0, err
	}

	places, err := site.Places(notes)
	if err != nil {
		return nil, nil, 0, err
	}

	return pages, places, len(notes), nil
}

// writePages replaces the Markdown files in dir with the pages.
func writePages(dir string, pages []site.Page) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err //nolint:wrapcheck // the error names the folder
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return err //nolint:wrapcheck // the error names the folder
	}
	defer func() { _ = root.Close() }()

	if err := removeMarkdown(root); err != nil {
		return err
	}

	for _, p := range pages {
		if err := root.MkdirAll(path.Dir(p.Path), 0o750); err != nil {
			return err //nolint:wrapcheck // the error names the folder
		}

		if err := root.WriteFile(p.Path, []byte(p.Contents), 0o600); err != nil {
			return err //nolint:wrapcheck // the error names the file
		}
	}

	return nil
}

// removeMarkdown removes every Markdown file under root.
func removeMarkdown(root *os.Root) error {
	//nolint:wrapcheck // the errors name the file
	return fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".md" {
			return err
		}

		return root.Remove(p)
	})
}

// writePlaces writes the places as JSON.
func writePlaces(file string, places []site.Place) error {
	data, err := json.Marshal(places)
	if err != nil {
		return fmt.Errorf("places: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		return err //nolint:wrapcheck // the error names the folder
	}

	//nolint:wrapcheck,gosec // the error names the file; the path is main's
	return os.WriteFile(file, append(data, '\n'), 0o600)
}

// count returns n and the noun, plural unless n is 1, such as "12 notes".
func count(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}

	return fmt.Sprintf("%d %s", n, noun)
}

// printf writes to w, ignoring errors: a failed terminal write has nowhere to go.
func printf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}
