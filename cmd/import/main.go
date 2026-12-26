// Command import gathers what the downloaded sources say about one chapter,
// such as "genesis-12", into a brief at tmp/briefs/<chapter>.md, for the agent
// to decide from.
//
// Usage:
//
//	import <chapter>
//
// It changes nothing in the vault. It applies
// internal/library/inconsistencies.yaml, and fails on a stale entry, a
// marked-up name or a TIPNR link to no record it does not list, or a verse of
// the chapter the Berean Standard Bible lacks. It exits 2 if it cannot write
// the brief.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/zerdaks/open-book/internal/legacybrief"
	"github.com/zerdaks/open-book/internal/library"
)

// Exit codes, shared with the other commands.
const (
	exitOK    = 0
	exitError = 2
)

const usage = "usage: import <chapter>"

// dirs are the sources and briefs folders.
type dirs struct {
	sources, briefs string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, dirs{sources: "tmp/sources", briefs: "tmp/briefs"},
		library.BuiltInInconsistencies()))
}

// run writes one chapter's brief and returns the exit code.
func run(args []string, stdout, stderr io.Writer, d dirs, inc io.Reader) int {
	if len(args) != 1 {
		printf(stderr, "%s\n", usage)

		return exitError
	}

	b, err := gather(args[0], d.sources, inc)
	if err != nil {
		printf(stderr, "import: %v\n", err)

		return exitError
	}

	path := filepath.Join(d.briefs, b.Slug+".md")

	if err = writeIn(d.briefs, b.Slug+".md", b.Markdown()); err != nil {
		printf(stderr, "import: %v\n", err)

		return exitError
	}

	records := len(b.TheographicPeople) + len(b.TheographicGroups) + len(b.TheographicPlaces) +
		len(b.TheographicEvents)

	printf(stdout, "%s: %s, %s, %s\n", path, count(len(b.Verses), "verse"), count(names(b), "name"),
		count(records, "Theographic record"))

	return exitOK
}

// gather collects what the sources in dir say about one chapter.
func gather(slug, dir string, inc io.Reader) (legacybrief.Brief, error) {
	book, chapter, err := legacybrief.ParseChapter(slug)
	if err != nil {
		return legacybrief.Brief{}, err
	}

	lib, err := library.LoadChecked(os.DirFS(dir), inc)
	if errors.Is(err, library.ErrInconsistency) {
		return legacybrief.Brief{}, err
	} else if err != nil {
		return legacybrief.Brief{}, fmt.Errorf("%s: %w", dir, err)
	}

	return legacybrief.Gather(lib, book, chapter)
}

// writeIn writes a file inside dir, creating dir if needed.
func writeIn(dir, name, contents string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err //nolint:wrapcheck // the error names the folder
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return err //nolint:wrapcheck // the error names the folder
	}
	defer func() { _ = root.Close() }()

	return root.WriteFile(name, []byte(contents), 0o600) //nolint:wrapcheck // the error names the file
}

// names counts the uses of names TIPNR records in the brief's verses.
func names(b legacybrief.Brief) int {
	n := 0
	for _, v := range b.Verses {
		n += len(v.Names)
	}

	return n
}

// count returns n and the noun, plural unless n is 1, such as "5 verses".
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
