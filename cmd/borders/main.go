// Command borders writes the border notes of one imported chapter, such as
// "genesis-10", into the vault's borders folder.
//
// Usage:
//
//	borders <chapter>
//
// It reads the chapter's borders file in agent/borders and resolves its names
// through agent/decisions. It keeps each note's style, and removes the
// chapter's border notes the file no longer lists. It changes no other note.
// It lists the problems that stop it and exits 1, or exits 2 if it cannot run;
// either way it changes nothing.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/borders"
	"github.com/zerdaks/open-book/internal/vault"
	"github.com/zerdaks/open-book/internal/write"
)

// Exit codes, as openbook write gives them.
const (
	exitOK       = 0
	exitProblems = 1
	exitError    = 2
)

// dirs holds the folders the command reads and writes.
type dirs struct {
	decisions, borders, vault string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, dirs{
		decisions: "agent/decisions",
		borders:   "agent/borders",
		vault:     "vault",
	}))
}

var errNotImported = errors.New("import it first")

// run writes one chapter's border notes and returns the exit code.
func run(args []string, stdout, stderr io.Writer, d dirs) int {
	if len(args) != 1 {
		_, _ = fmt.Fprintln(stderr, "usage: borders <chapter>")

		return exitError
	}

	chapter := args[0]

	result, problems, err := notes(chapter, d)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "borders: %v\n", err)

		return exitError
	}

	if len(problems) > 0 {
		for _, p := range problems {
			_, _ = fmt.Fprintf(stdout, "%s: %s\n", chapter, p)
		}

		_, _ = fmt.Fprintf(stdout, "%s: %d problems, nothing written\n", chapter, len(problems))

		return exitProblems
	}

	written, err := write.Save(d.vault, result.Files)
	if err == nil {
		err = write.Remove(d.vault, result.Removed)
	}

	if err != nil {
		_, _ = fmt.Fprintf(stderr, "borders: %v\n", err)

		return exitError
	}

	_, _ = fmt.Fprintf(stdout, "%s: %d written, %d unchanged, %d removed\n",
		d.vault, written, len(result.Files)-written, len(result.Removed))

	return exitOK
}

// notes works out a chapter's border notes without changing the vault.
func notes(chapter string, d dirs) (borders.Result, []string, error) {
	vaultNotes, err := vault.ReadVault(os.DirFS(d.vault))
	if err != nil {
		return borders.Result{}, nil, err
	}

	imported := slices.ContainsFunc(vaultNotes, func(n vault.Note) bool {
		return n.Name == chapter && strings.HasPrefix(n.Path, "bible/")
	})
	if !imported {
		return borders.Result{}, nil, fmt.Errorf("%s has no chapter note in %s: %w", chapter, d.vault, errNotImported)
	}

	decisions, err := write.ReadDecisions(os.DirFS(d.decisions))
	if err != nil {
		return borders.Result{}, nil, fmt.Errorf("%s: %w", d.decisions, err)
	}

	found, problems, err := borders.Read(os.DirFS(d.borders), chapter, decisions)
	if err != nil || len(problems) > 0 {
		return borders.Result{}, problems, err
	}

	return borders.Notes(chapter, found, vaultNotes)
}
