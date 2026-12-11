// Command openbook works on the Open Book vault.
//
// Usage:
//
//	openbook check [vault]
//
// check reports every way the vault breaks the conventions in
// agent/conventions.md, one problem per line, and changes nothing. vault
// defaults to "vault". It exits 1 if it finds problems.
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/zerdaks/open-book/internal/vault"
)

const usage = "usage: openbook check [vault]"

// Exit codes: problems found, or the command could not run.
const (
	exitOK       = 0
	exitProblems = 1
	exitError    = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, os.DirFS))
}

// run runs one subcommand and returns the exit code. open opens a folder as
// a file system.
func run(args []string, stdout, stderr io.Writer, open func(dir string) fs.FS) int {
	if len(args) == 0 {
		printf(stderr, "%s\n", usage)

		return exitError
	}

	switch args[0] {
	case "check":
		return check(args[1:], stdout, stderr, open)
	default:
		printf(stderr, "openbook: unknown command %q\n%s\n", args[0], usage)

		return exitError
	}
}

// check reads the vault, prints every problem and a summary, and returns
// exitProblems if there are any.
func check(args []string, stdout, stderr io.Writer, open func(dir string) fs.FS) int {
	dir := "vault"

	switch len(args) {
	case 0:
	case 1:
		dir = args[0]
	default:
		printf(stderr, "%s\n", usage)

		return exitError
	}

	notes, err := vault.ReadVault(open(dir))
	if err != nil {
		printf(stderr, "openbook: %v\n", err)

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

// printf writes to w. A failed write to the terminal has nowhere to be
// reported, so its error is ignored.
func printf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}
