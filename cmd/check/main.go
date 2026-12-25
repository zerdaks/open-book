// Command check checks the notes in vault, then the decisions in agent/decisions,
// and changes nothing. It stops at the first problem.
//
// Usage:
//
//	check
//
// It exits 1 if it finds a problem, cannot read a file or is given arguments.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/notes"
)

var errUsage = errors.New("usage: check")

func main() {
	if err := run(os.Args[1:], os.Stdout, os.DirFS("vault"), os.DirFS("agent/decisions")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run returns the first problem in the notes, then in the decisions.
func run(args []string, stdout io.Writer, vault, folder fs.FS) error {
	if len(args) > 0 {
		return errUsage
	}

	allNotes, err := notes.Load(vault)
	if err != nil {
		return fmt.Errorf("vault: %w", err)
	}

	if err = allNotes.Check(); err != nil {
		return fmt.Errorf("vault: %w", err)
	}

	allDecisions, err := decisions.Load(folder)
	if err != nil {
		return fmt.Errorf("agent/decisions: %w", err)
	}

	if err = allDecisions.Check(); err != nil {
		return fmt.Errorf("agent/decisions: %w", err)
	}

	_, _ = fmt.Fprintln(stdout, "vault and agent/decisions: no problems")

	return nil
}
