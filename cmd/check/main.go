// Command check reports every way the vault breaks the conventions in
// agent/conventions.md, one problem per line, and changes nothing.
//
// Usage:
//
//	check [vault]
//
// vault defaults to "vault". It exits 1 if it finds problems, or 2 if it
// cannot read the vault.
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/zerdaks/open-book/internal/vault"
)

// Exit codes, shared with the other commands.
const (
	exitOK       = 0
	exitProblems = 1
	exitError    = 2
)

const usage = "usage: check [vault]"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, os.DirFS))
}

// run checks the vault and returns the exit code.
func run(args []string, stdout, stderr io.Writer, open func(string) fs.FS) int {
	if len(args) > 1 {
		printf(stderr, "%s\n", usage)

		return exitError
	}

	dir := "vault"
	if len(args) == 1 {
		dir = args[0]
	}

	notes, err := vault.ReadVault(open(dir))
	if err != nil {
		printf(stderr, "check: %v\n", err)

		return exitError
	}

	problems := vault.Check(notes)
	for _, p := range problems {
		printf(stdout, "%s/%s\n", dir, p)
	}

	if len(problems) == 0 {
		printf(stdout, "%s: %s, no problems\n", dir, count(len(notes), "note"))

		return exitOK
	}

	printf(stdout, "%s: %s, %s\n", dir, count(len(notes), "note"), count(len(problems), "problem"))

	return exitProblems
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
