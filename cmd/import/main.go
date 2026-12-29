// Command import gathers what the sources in tmp/sources say about one chapter, and
// writes its brief into docs/briefs, with every ID in the sources in source-ids.yaml. If
// the sources have a problem, it keeps the old files.
//
// Usage:
//
//	import <chapter>
//
// The chapter is the name of its note, such as genesis-12. It exits 1 if it finds a
// problem, cannot read or write a file, or is not given one chapter.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/sources"
)

const sourceIDsFile = "source-ids.yaml"

var errUsage = errors.New("usage: import <chapter>")

func main() {
	if err := run(os.Args[1:], os.Stdout, os.DirFS("tmp/sources"), "docs/briefs"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, folder fs.FS, dir string) error {
	if len(args) != 1 {
		return errUsage
	}

	chapter, err := bible.ParseChapter(args[0])
	if err != nil {
		return err
	}

	all, err := sources.Load(folder)
	if err != nil {
		return fmt.Errorf("tmp/sources: %w", err)
	}

	made, err := brief.New(all, chapter)
	if err != nil {
		return fmt.Errorf("%s: %w", chapter, err)
	}

	data, err := brief.Save(made)
	if err != nil {
		return fmt.Errorf("%s: %w", chapter, err)
	}

	file := chapter.String() + ".yaml"
	if err = save(dir, file, data); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}

	_, _ = fmt.Fprintf(stdout, "%s/%s: verses: %d\n", dir, file, len(made.Verses))

	ids, err := brief.SaveSourceIDs(brief.NewSourceIDs(all))
	if err != nil {
		return fmt.Errorf("%s: %w", sourceIDsFile, err)
	}

	if err = save(dir, sourceIDsFile, ids); err != nil {
		return fmt.Errorf("%s: %w", sourceIDsFile, err)
	}

	_, _ = fmt.Fprintf(stdout, "%s/%s\n", dir, sourceIDsFile)

	return nil
}

func save(dir, file string, data []byte) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create folder: %w", err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open folder: %w", err)
	}
	defer func() { _ = root.Close() }()

	if err = root.WriteFile(file, data, 0o644); err != nil {
		return fmt.Errorf("save: %w", err)
	}

	return nil
}
