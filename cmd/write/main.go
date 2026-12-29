// Command write writes the notes of every chapter in docs/decisions into vault, in Bible
// order. It makes them from each chapter's brief in docs/briefs, the decisions, and the
// chapter's current note, if there is one. If a brief is missing, or any of these or a new
// note has a problem, it writes nothing. It does not read the vault's other notes. If two
// chapters make the same note, it writes the later one's.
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
	"maps"
	"os"
	"path"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/write"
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

	mappings, err := write.LoadMappings(mappingsFolder)
	if err != nil {
		return fmt.Errorf("internal/write/mappings: %w", err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open folder: %w", err)
	}
	defer func() { _ = root.Close() }()

	files := map[string][]byte{}

	for _, chapter := range bible.Chapters {
		if _, ok := allDecisions.Links[chapter.String()]; !ok {
			continue
		}

		chapterBrief, err := loadBrief(briefsFolder, chapter)
		if err != nil {
			return fmt.Errorf("docs/briefs: %w", err)
		}

		current, err := notes.LoadChapter(os.DirFS(dir), chapter)
		if err != nil {
			return fmt.Errorf("vault: %w", err)
		}

		made, err := write.NewNotes(chapterBrief, allDecisions, mappings, current, chapter)
		if err != nil {
			return fmt.Errorf("%s: %w", chapter, err)
		}

		chapterFiles, err := newFiles(made)
		if err != nil {
			return fmt.Errorf("%s: %w", chapter, err)
		}

		if err = notes.Check(chapterFiles); err != nil {
			return fmt.Errorf("%s: %w", chapter, err)
		}

		maps.Copy(files, chapterFiles)
	}

	if err := saveFiles(root, files); err != nil {
		return err
	}

	_, _ = fmt.Fprintf(stdout, "%s: notes: %d\n", dir, len(files))

	return nil
}

func loadBrief(folder fs.FS, chapter bible.Chapter) (brief.Brief, error) {
	file := chapter.String() + ".yaml"

	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return brief.Brief{}, fmt.Errorf("reading brief: %w", err)
	}

	loaded, err := brief.Load(data)
	if err != nil {
		return brief.Brief{}, fmt.Errorf("%s: %w", file, err)
	}

	return loaded, nil
}

// newFiles returns each note's file by path.
func newFiles(made *notes.Notes) (map[string][]byte, error) {
	files := map[string][]byte{}

	for name, chapter := range made.Chapters {
		dash := strings.LastIndex(name, "-") // "1-samuel-3" is in "bible/1-samuel"
		file := "bible/" + name[:dash] + "/" + name + ".md"
		if err := addFile(files, file, chapter); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}

	for name, person := range made.People {
		file := "people/" + name + ".md"
		if err := addFile(files, file, person); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}

	for name, place := range made.Places {
		file := "places/" + name + ".md"
		if err := addFile(files, file, place); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}

	for name, group := range made.Groups {
		file := "groups/" + name + ".md"
		if err := addFile(files, file, group); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}

	for name, event := range made.Events {
		file := "events/" + name + ".md"
		if err := addFile(files, file, event); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}

	for name, period := range made.Periods {
		file := "periods/" + name + ".md"
		if err := addFile(files, file, period); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}

	return files, nil
}

func addFile[T model.Chapter | model.Person | model.Place | model.Group | model.Event | model.Period](
	files map[string][]byte, file string, note T,
) error {
	data, err := model.SaveNote(note)
	if err != nil {
		return err
	}

	files[file] = data

	return nil
}

func saveFiles(root *os.Root, files map[string][]byte) error {
	for file, data := range files {
		if err := root.MkdirAll(path.Dir(file), 0o750); err != nil {
			return fmt.Errorf("%s: create folder: %w", file, err)
		}

		if err := root.WriteFile(file, data, 0o644); err != nil {
			return fmt.Errorf("%s: save: %w", file, err)
		}
	}

	return nil
}
