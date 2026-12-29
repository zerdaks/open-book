// Command write deletes the notes in groups, events and periods in vault, then writes the
// notes of every chapter in docs/decisions, from its brief in docs/briefs, the decisions
// and its current note. It stops at the first problem.
//
// Usage:
//
//	write
//
// It exits 1 if it finds a problem, cannot read or write a file, or is given arguments.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/write"
	"github.com/zerdaks/open-book/internal/write/mappings"
)

var errUsage = errors.New("usage: write")

func main() {
	err := run(
		os.Args[1:],
		os.Stdout,
		os.DirFS("docs/briefs"),
		os.DirFS("docs/decisions"),
		os.DirFS("internal/write/mappings"),
		"vault",
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, briefsFolder, decisionsFolder, mappingsFolder fs.FS, dir string) error {
	if len(args) > 0 {
		return errUsage
	}

	allDecisions, err := decisions.Load(decisionsFolder)
	if err != nil {
		return fmt.Errorf("docs/decisions: %w", err)
	}

	allMappings, err := mappings.Load(mappingsFolder)
	if err != nil {
		return fmt.Errorf("internal/write/mappings: %w", err)
	}

	schemas, err := model.LoadSchemas(model.SchemaFiles)
	if err != nil {
		return fmt.Errorf("loading schemas: %w", err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open folder: %w", err)
	}
	defer func() { _ = root.Close() }()

	if err := deleteFiles(root); err != nil {
		return err
	}

	saved := 0

	for _, chapter := range bible.Chapters {
		if _, ok := allDecisions.Links[chapter.String()]; !ok {
			continue
		}

		chapterBrief, err := brief.LoadChapter(briefsFolder, chapter)
		if err != nil {
			return fmt.Errorf("docs/briefs: %w", err)
		}

		chapterNote, err := notes.LoadChapter(os.DirFS(dir), chapter)
		if err != nil {
			return fmt.Errorf("vault: %w", err)
		}

		chapterNotes, err := write.NewNotes(
			chapterBrief, allDecisions, allMappings, chapterNote, chapter,
		)
		if err != nil {
			return fmt.Errorf("%s: %w", chapter, err)
		}

		count, err := saveNotes(root, schemas, chapterNotes)
		if err != nil {
			return fmt.Errorf("%s: %w", chapter, err)
		}

		saved += count
	}

	_, _ = fmt.Fprintf(stdout, "%s: notes: %d\n", dir, saved)

	return nil
}

func saveNotes(root *os.Root, schemas *model.Schemas, made *notes.Notes) (int, error) {
	saved := 0

	for name, chapter := range made.Chapters {
		dash := strings.LastIndex(name, "-") // "1-samuel-3" is in "bible/1-samuel"
		file := "bible/" + name[:dash] + "/" + name + ".md"
		if err := saveNote(root, schemas, file, chapter); err != nil {
			return 0, err
		}

		saved++
	}

	for name, person := range made.People {
		file := "people/" + name + ".md"
		if err := saveNote(root, schemas, file, person); err != nil {
			return 0, err
		}

		saved++
	}

	for name, place := range made.Places {
		file := "places/" + name + ".md"
		if err := saveNote(root, schemas, file, place); err != nil {
			return 0, err
		}

		saved++
	}

	for name, group := range made.Groups {
		file := "groups/" + name + ".md"
		if err := saveNote(root, schemas, file, group); err != nil {
			return 0, err
		}

		saved++
	}

	for name, event := range made.Events {
		file := "events/" + name + ".md"
		if err := saveNote(root, schemas, file, event); err != nil {
			return 0, err
		}

		saved++
	}

	for name, period := range made.Periods {
		file := "periods/" + name + ".md"
		if err := saveNote(root, schemas, file, period); err != nil {
			return 0, err
		}

		saved++
	}

	return saved, nil
}

func saveNote[T model.Chapter | model.Person | model.Place | model.Group | model.Event | model.Period](
	root *os.Root, schemas *model.Schemas, file string, note T,
) error {
	data, err := model.SaveNote(note)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}

	if err := notes.Check(schemas, file, data); err != nil {
		return err
	}

	if err := root.MkdirAll(path.Dir(file), 0o750); err != nil {
		return fmt.Errorf("%s: create folder: %w", file, err)
	}

	if err := root.WriteFile(file, data, 0o644); err != nil {
		return fmt.Errorf("%s: save: %w", file, err)
	}

	return nil
}

func deleteFiles(root *os.Root) error {
	for _, pattern := range []string{"groups/*.md", "events/*.md", "periods/*.md"} {
		files, _ := fs.Glob(root.FS(), pattern) // it fails only on a malformed pattern

		for _, file := range files {
			if err := root.Remove(file); err != nil {
				return fmt.Errorf("%s: delete: %w", file, err)
			}
		}
	}

	return nil
}
