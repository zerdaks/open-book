// Command openbook works on the Open Book vault.
//
// Usage:
//
//	openbook fetch [folder]
//	openbook import <chapter>
//	openbook write <chapter>
//	openbook check [vault]
//	openbook site [vault]
//
// fetch downloads every source file into folder, which defaults to
// "tmp/sources", and records each file's download day and SHA-256 checksum in
// its manifest.json.
//
// import gathers what the downloaded sources say about one chapter, such as
// "genesis-12", into a brief at tmp/briefs/<chapter>.md, for the agent to
// decide from. It changes nothing in the vault. It applies
// inconsistencies.yaml, and fails on a stale entry, a marked-up name or a TIPNR
// link to no record it does not list, or a verse of the chapter the Berean
// Standard Bible lacks.
//
// write writes one chapter's note, and the notes of the people, places, groups,
// events and periods it involves, into the vault. It works from the downloaded
// sources and the decisions in agent/decisions, and keeps the body of a note
// that exists. It lists whatever the sources say that no decision covers, which
// the notes leave out, and then exits 1. It also lists the family facts
// that only one source gives, and the facts left blank. If a decision cannot
// be followed, it writes nothing and exits 2.
//
// check reports every way the vault breaks the conventions in
// agent/conventions.md, one problem per line, and changes nothing. vault
// defaults to "vault". It exits 1 if it finds problems.
//
// site writes the reading site's pages from vault, which defaults to "vault",
// and from CREDITS.md, into site/src/pages as plain Markdown. It first removes
// every Markdown file in that folder, since they are all generated, and leaves
// other files alone. It also writes site/public/places.json, the places the
// site's maps draw.
package main

import (
	"context"
	_ "embed" // for inconsistenciesYAML
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/site"
	"github.com/zerdaks/open-book/internal/sources"
	"github.com/zerdaks/open-book/internal/vault"
	"github.com/zerdaks/open-book/internal/write"
)

const usage = `usage: openbook fetch [folder]
       openbook import <chapter>
       openbook write <chapter>
       openbook check [vault]
       openbook site [vault]`

// Folders import and write read the sources and decisions from, and write
// briefs and notes to.
const (
	sourcesDir   = "tmp/sources"
	briefsDir    = "tmp/briefs"
	decisionsDir = "agent/decisions"
	vaultDir     = "vault"
	// inconsistenciesFile is the file built into the command.
	inconsistenciesFile = "cmd/openbook/inconsistencies.yaml"
)

//go:embed inconsistencies.yaml
var inconsistenciesYAML string

// Files site reads and writes.
const (
	creditsFile = "CREDITS.md"
	pagesDir    = "site/src/pages"
	// placesFile is served as is, as /places.json.
	placesFile = "site/public/places.json"
)

// Exit codes: problems found or decisions missing, or the command could not run.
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
	// inconsistencies opens inconsistencies.yaml.
	inconsistencies func() io.Reader
	// decisionsDir and vaultDir are the folders write reads the decisions from
	// and writes notes to.
	decisionsDir, vaultDir string
	// creditsFile, pagesDir and placesFile are the files and folder site
	// reads and writes.
	creditsFile, pagesDir, placesFile string
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], env{
		stdout: os.Stdout,
		stderr: os.Stderr,
		open:   os.DirFS,
		client: &http.Client{Timeout: 10 * time.Minute},
		now:    time.Now,
		files:  sources.Files,

		sourcesDir:      sourcesDir,
		briefsDir:       briefsDir,
		inconsistencies: func() io.Reader { return strings.NewReader(inconsistenciesYAML) },

		decisionsDir: decisionsDir,
		vaultDir:     vaultDir,

		creditsFile: creditsFile,
		pagesDir:    pagesDir,
		placesFile:  placesFile,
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
	case "import", "write":
		if len(args) != 1 {
			printf(e.stderr, "%s\n", usage)

			return exitError
		}

		if command == "write" {
			return writeChapter(args[0], e)
		}

		return importChapter(args[0], e)
	case "check":
		return check(argOr(args, vaultDir), e)
	case "site":
		return writeSite(argOr(args, vaultDir), e)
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

// gather reads the sources and collects what they say about one chapter.
func gather(slug string, e env) (*sources.Library, brief.Brief, error) {
	book, chapter, err := brief.ParseChapter(slug)
	if err != nil {
		return nil, brief.Brief{}, err
	}

	inc, err := sources.ReadInconsistencies(e.inconsistencies())
	if err != nil {
		return nil, brief.Brief{}, fmt.Errorf("%s: %w", inconsistenciesFile, err)
	}

	lib, err := sources.Load(e.open(e.sourcesDir), inc)
	if errors.Is(err, sources.ErrInconsistency) {
		return nil, brief.Brief{}, fmt.Errorf("%s: %w", inconsistenciesFile, err)
	} else if err != nil {
		return nil, brief.Brief{}, fmt.Errorf("%s: %w", e.sourcesDir, err)
	}

	b, err := brief.Gather(lib, book, chapter)

	return lib, b, err
}

// importChapter writes the brief for one chapter.
func importChapter(slug string, e env) int {
	_, b, err := gather(slug, e)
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

// writeChapter writes one chapter's notes into the vault, and lists what is
// undecided, from one source only, or blank.
func writeChapter(slug string, e env) int {
	result, err := chapterNotes(slug, e)
	if err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	written, err := write.Save(e.vaultDir, result.Files)
	if err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	for _, u := range result.Undecided {
		printf(e.stdout, "%s: %s\n", slug, u)
	}

	for _, o := range result.OneSource {
		printf(e.stdout, "only %s\n", o)
	}

	for _, b := range result.Blank {
		printf(e.stdout, "blank: %s\n", b)
	}

	printf(e.stdout, "%s: %s written, %d unchanged, %d undecided\n",
		e.vaultDir, count(written, "note"), len(result.Files)-written, len(result.Undecided))

	if len(result.Undecided) > 0 {
		return exitProblems
	}

	return exitOK
}

// chapterNotes works out a chapter's notes without changing the vault.
func chapterNotes(slug string, e env) (write.Result, error) {
	lib, b, err := gather(slug, e)
	if err != nil {
		return write.Result{}, err
	}

	decisions, err := write.ReadDecisions(e.open(e.decisionsDir))
	if err != nil {
		return write.Result{}, fmt.Errorf("%s: %w", e.decisionsDir, err)
	}

	notes, err := vault.ReadVault(e.open(e.vaultDir))
	if err != nil {
		return write.Result{}, err
	}

	return write.Chapter(lib, b, decisions, notes)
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
// the credits, and the list of places its maps draw.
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

	places, err := site.Places(notes)
	if err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	if err := writePages(e.pagesDir, pages); err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	if err := writePlaces(e.placesFile, places); err != nil {
		printf(e.stderr, "openbook: %v\n", err)

		return exitError
	}

	printf(e.stdout, "%s: %s from %s\n", e.pagesDir, count(len(pages), "page"), count(len(notes), "note"))
	printf(e.stdout, "%s: %s\n", e.placesFile, count(len(places), "place"))

	return exitOK
}

// writePages replaces the Markdown files in dir with the pages. It leaves other
// files alone, and cannot change a file outside dir.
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

// writePlaces writes the places as JSON to file, making its folder if need be.
func writePlaces(file string, places []site.Place) error {
	data, err := json.Marshal(places)
	if err != nil {
		return fmt.Errorf("places: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(file), 0o750); err != nil {
		return err //nolint:wrapcheck // the error names the folder
	}

	return os.WriteFile(file, append(data, '\n'), 0o600) //nolint:wrapcheck // the error names the file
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
