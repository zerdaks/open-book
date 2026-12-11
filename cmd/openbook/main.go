// Command openbook works on the Open Book vault.
//
// Usage:
//
//	openbook fetch [folder]
//	openbook import <chapter>
//	openbook check [vault]
//	openbook site [vault]
//
// fetch downloads every source file into folder, which defaults to
// "tmp/sources", and records each file's download day and SHA-256 checksum in
// its manifest.json.
//
// import gathers what the downloaded sources say about one chapter, such as
// "genesis-12", into a brief at tmp/briefs/<chapter>.md, for the agent to
// decide from. It changes nothing in the vault.
//
// check reports every way the vault breaks the conventions in
// agent/conventions.md, one problem per line, and changes nothing. vault
// defaults to "vault". It exits 1 if it finds problems.
//
// site writes the reading site's pages from vault, which defaults to "vault",
// and from CREDITS.md, into site/src/pages as plain Markdown. It first removes
// whatever that folder holds, since every page in it is generated.
package main

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/site"
	"github.com/zerdaks/open-book/internal/sources"
	"github.com/zerdaks/open-book/internal/vault"
)

const usage = `usage: openbook fetch [folder]
       openbook import <chapter>
       openbook check [vault]
       openbook site [vault]`

// Folders import reads the sources from and writes briefs to.
const (
	sourcesDir = "tmp/sources"
	briefsDir  = "tmp/briefs"
)

// Files site reads and writes.
const (
	creditsFile = "CREDITS.md"
	pagesDir    = "site/src/pages"
)

// Exit codes: problems found, or the command could not run.
const (
	exitOK       = 0
	exitProblems = 1
	exitError    = 2
)

// env holds what a subcommand reads and writes outside its arguments, so tests
// can replace it.
type env struct {
	stdout io.Writer
	stderr io.Writer
	// open opens a folder as a file system.
	open func(dir string) fs.FS
	// client downloads source files.
	client *http.Client
	// now returns the current time.
	now func() time.Time
	// files lists the source files fetch downloads.
	files []sources.File
	// sourcesDir and briefsDir are the folders import reads and writes.
	sourcesDir, briefsDir string
	// creditsFile and pagesDir are the file and folder site reads and writes.
	creditsFile, pagesDir string
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], env{
		stdout: os.Stdout,
		stderr: os.Stderr,
		open:   os.DirFS,
		client: &http.Client{Timeout: 10 * time.Minute},
		now:    time.Now,
		files:  sources.Files,

		sourcesDir: sourcesDir,
		briefsDir:  briefsDir,

		creditsFile: creditsFile,
		pagesDir:    pagesDir,
	}))
}

// run runs one subcommand and returns the exit code.
func run(ctx context.Context, args []string, e env) int {
	if len(args) == 0 {
		printf(e.stderr, "%s\n", usage)

		return exitError
	}

	command, args := args[0], args[1:]

	if len(args) > 1 {
		printf(e.stderr, "%s\n", usage)

		return exitError
	}

	switch command {
	case "fetch":
		return fetch(ctx, argOr(args, sourcesDir), e)
	case "import":
		if len(args) != 1 {
			printf(e.stderr, "%s\n", usage)

			return exitError
		}

		return importChapter(args[0], e)
	case "check":
		return check(argOr(args, "vault"), e)
	case "site":
		return writeSite(argOr(args, "vault"), e)
	default:
		printf(e.stderr, "openbook: unknown command %q\n%s\n", command, usage)

		return exitError
	}
}

// argOr returns the only argument, or fallback if there is none.
func argOr(args []string, fallback string) string {
	for _, arg := range args {
		return arg
	}

	return fallback
}

// fetch downloads every source file into dir and writes its manifest. It stops
// at the first failure, leaving the manifest of the last complete fetch.
func fetch(ctx context.Context, dir string, e env) int {
	records := make([]sources.Record, 0, len(e.files))

	for _, f := range e.files {
		record, err := sources.Fetch(ctx, e.client, f, dir, e.now())
		if err != nil {
			printf(e.stderr, "openbook: %v\n%s/%s was not updated; run fetch again\n", err, dir, sources.ManifestName)

			return exitError
		}

		printf(e.stdout, "%s/%s  sha256 %s\n", dir, f.Name, record.SHA256)

		records = append(records, record)
	}

	if err := sources.WriteManifest(dir, records); err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	printf(e.stdout, "%s: %s, recorded in %s\n", dir, count(len(records), "file"), sources.ManifestName)

	return exitOK
}

// importChapter writes the brief for one chapter.
func importChapter(slug string, e env) int {
	book, chapter, err := brief.ParseChapter(slug)
	if err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	lib, err := sources.Load(e.open(e.sourcesDir))
	if err != nil {
		printf(e.stderr, "openbook: %s: %v\n", e.sourcesDir, err)

		return exitError
	}

	b, err := brief.Gather(lib, book, chapter)
	if err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	path := filepath.Join(e.briefsDir, b.Slug+".md")

	if err = writeIn(e.briefsDir, b.Slug+".md", b.Markdown()); err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	records := len(b.TheographicPeople) + len(b.TheographicGroups) + len(b.TheographicPlaces) +
		len(b.TheographicEvents)

	printf(e.stdout, "%s: %s, %s, %s\n", path, count(len(b.Verses), "verse"), count(names(b), "name"),
		count(records, "Theographic record"))

	return exitOK
}

// writeIn writes a file in dir, creating dir if needed. The file cannot be
// written outside dir.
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
func names(b brief.Brief) int {
	n := 0
	for _, v := range b.Verses {
		n += len(v.Names)
	}

	return n
}

// check reads the vault, prints every problem and a summary, and returns
// exitProblems if there are any.
func check(dir string, e env) int {
	notes, err := vault.ReadVault(e.open(dir))
	if err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	problems := vault.Check(notes)
	for _, p := range problems {
		printf(e.stdout, "%s/%s\n", dir, p)
	}

	if len(problems) == 0 {
		printf(e.stdout, "%s: %s, no problems\n", dir, count(len(notes), "note"))

		return exitOK
	}

	printf(e.stdout, "%s: %s, %s\n", dir, count(len(notes), "note"), count(len(problems), "problem"))

	return exitProblems
}

// writeSite replaces the site's pages with those generated from the vault and
// the credits.
func writeSite(dir string, e env) int {
	notes, err := vault.ReadVault(e.open(dir))
	if err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	credits, err := os.ReadFile(e.creditsFile)
	if err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	pages, err := site.Pages(notes, string(credits))
	if err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	if err := writePages(e.pagesDir, pages); err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	printf(e.stdout, "%s: %s from %s\n", e.pagesDir, count(len(pages), "page"), count(len(notes), "note"))

	return exitOK
}

// writePages empties dir and writes the pages into it. No page can be written
// outside dir.
func writePages(dir string, pages []site.Page) error {
	if err := os.RemoveAll(dir); err != nil {
		return err //nolint:wrapcheck // the error names the folder
	}

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err //nolint:wrapcheck // the error names the folder
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return err //nolint:wrapcheck // the error names the folder
	}
	defer func() { _ = root.Close() }()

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
