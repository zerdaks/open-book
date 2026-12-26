// Command write writes one chapter's note, and the notes of the people, places,
// groups, events and periods it involves, into the vault.
//
// Usage:
//
//	write <chapter>
//
// It works from the downloaded sources and the decisions in docs/decisions,
// and keeps the body of a note that exists. It lists whatever the sources say
// that no decision covers, which the notes leave out, and then exits 1. It also
// lists the family facts that only one source gives, the facts left blank, and
// the place IDs a decision repeats or overrides from the sources' links. If a
// decision cannot be followed, it writes nothing and exits 2.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/zerdaks/open-book/internal/legacybrief"
	"github.com/zerdaks/open-book/internal/legacywrite"
	"github.com/zerdaks/open-book/internal/library"
	"github.com/zerdaks/open-book/internal/vault"
)

// Exit codes, shared with the other commands.
const (
	exitOK       = 0
	exitProblems = 1
	exitError    = 2
)

const usage = "usage: write <chapter>"

// dirs are the sources, decisions and vault folders.
type dirs struct {
	sources, decisions, vault string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr,
		dirs{sources: "tmp/sources", decisions: "docs/decisions", vault: "vault"},
		library.BuiltInInconsistencies()))
}

// run writes one chapter's notes, lists what needs attention, and returns the
// exit code.
func run(args []string, stdout, stderr io.Writer, d dirs, inc io.Reader) int {
	if len(args) != 1 {
		printf(stderr, "%s\n", usage)

		return exitError
	}

	slug := args[0]

	result, err := chapterNotes(slug, d, inc)
	if err != nil {
		printf(stderr, "write: %v\n", err)

		return exitError
	}

	written, err := legacywrite.Save(d.vault, result.Files)
	if err != nil {
		printf(stderr, "write: %v\n", err)

		return exitError
	}

	for _, u := range result.Undecided {
		printf(stdout, "%s: %s\n", slug, u)
	}

	for _, o := range result.OneSource {
		printf(stdout, "only %s\n", o)
	}

	for _, l := range result.Linked {
		printf(stdout, "linked: %s\n", l)
	}

	for _, b := range result.Blank {
		printf(stdout, "blank: %s\n", b)
	}

	printf(stdout, "%s: %s written, %d unchanged, %d undecided\n",
		d.vault, count(written, "note"), len(result.Files)-written, len(result.Undecided))

	if len(result.Undecided) > 0 {
		return exitProblems
	}

	return exitOK
}

// chapterNotes works out a chapter's notes without changing the vault.
func chapterNotes(slug string, d dirs, inc io.Reader) (legacywrite.Result, error) {
	book, chapter, err := legacybrief.ParseChapter(slug)
	if err != nil {
		return legacywrite.Result{}, err
	}

	lib, err := library.LoadChecked(os.DirFS(d.sources), inc)
	if errors.Is(err, library.ErrInconsistency) {
		return legacywrite.Result{}, err
	} else if err != nil {
		return legacywrite.Result{}, fmt.Errorf("%s: %w", d.sources, err)
	}

	b, err := legacybrief.Gather(lib, book, chapter)
	if err != nil {
		return legacywrite.Result{}, err
	}

	decisions, err := legacywrite.ReadDecisions(os.DirFS(d.decisions))
	if err != nil {
		return legacywrite.Result{}, fmt.Errorf("%s: %w", d.decisions, err)
	}

	notes, err := vault.ReadVault(os.DirFS(d.vault))
	if err != nil {
		return legacywrite.Result{}, err
	}

	return legacywrite.Chapter(lib, b, decisions, notes)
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
