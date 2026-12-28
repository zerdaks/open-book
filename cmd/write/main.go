// Command write writes one chapter's note, and the notes of the people, places,
// groups, events and periods it involves, into vault. It makes them from the
// chapter's brief in docs/briefs, the decisions in docs/decisions, and the chapter's
// current note, if there is one. If the brief is missing, or any of these has a problem,
// it writes nothing. It does not read the vault's other notes.
//
// Usage:
//
//	write <chapter>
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
	"path"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
	"github.com/zerdaks/open-book/internal/write"
)

var errUsage = errors.New("usage: write <chapter>")

func main() {
	if err := run(os.Args[1:], os.Stdout, os.DirFS("docs/briefs"), os.DirFS("docs/decisions"), os.DirFS("internal/write/mappings"), "vault"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run writes the chapter's notes into the vault in dir.
func run(args []string, stdout io.Writer, briefsFolder, decisionsFolder, mappingsFolder fs.FS, dir string) error {
	if len(args) != 1 {
		return errUsage
	}

	chapter, err := bible.ParseChapter(args[0])
	if err != nil {
		return err
	}

	chapterBrief, err := loadBrief(briefsFolder, chapter)
	if err != nil {
		return fmt.Errorf("docs/briefs: %w", err)
	}

	allDecisions, err := decisions.Load(decisionsFolder)
	if err != nil {
		return fmt.Errorf("docs/decisions: %w", err)
	}

	mappings, err := write.LoadMappings(mappingsFolder)
	if err != nil {
		return fmt.Errorf("internal/write/mappings: %w", err)
	}

	current, err := notes.LoadChapter(os.DirFS(dir), chapter)
	if err != nil {
		return fmt.Errorf("vault: %w", err)
	}

	made, err := write.NewNotes(chapterBrief, allDecisions, mappings, current, chapter)
	if err != nil {
		return fmt.Errorf("%s: %w", chapter, err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open folder: %w", err)
	}
	defer func() { _ = root.Close() }()

	saved, err := saveNotes(root, made)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintf(stdout, "%s: notes: %d\n", dir, saved)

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

// saveNotes saves every note, and returns how many there are.
func saveNotes(root *os.Root, made *notes.Notes) (int, error) {
	for name, chapter := range made.Chapters {
		dash := strings.LastIndex(name, "-") // "1-samuel-3" is in "bible/1-samuel"
		file := "bible/" + name[:dash] + "/" + name + ".md"
		if err := save(root, file, chapter); err != nil {
			return 0, fmt.Errorf("%s: %w", file, err)
		}
	}

	for name, person := range made.People {
		file := "people/" + name + ".md"
		if err := save(root, file, person); err != nil {
			return 0, fmt.Errorf("%s: %w", file, err)
		}
	}

	for name, place := range made.Places {
		file := "places/" + name + ".md"
		if err := save(root, file, place); err != nil {
			return 0, fmt.Errorf("%s: %w", file, err)
		}
	}

	for name, group := range made.Groups {
		file := "groups/" + name + ".md"
		if err := save(root, file, group); err != nil {
			return 0, fmt.Errorf("%s: %w", file, err)
		}
	}

	for name, event := range made.Events {
		file := "events/" + name + ".md"
		if err := save(root, file, event); err != nil {
			return 0, fmt.Errorf("%s: %w", file, err)
		}
	}

	for name, period := range made.Periods {
		file := "periods/" + name + ".md"
		if err := save(root, file, period); err != nil {
			return 0, fmt.Errorf("%s: %w", file, err)
		}
	}

	return len(made.Chapters) + len(made.People) + len(made.Places) +
		len(made.Groups) + len(made.Events) + len(made.Periods), nil
}

func save[T model.Chapter | model.Person | model.Place | model.Group | model.Event | model.Period](
	root *os.Root, file string, note T,
) error {
	data, err := model.SaveNote(note)
	if err != nil {
		return err
	}

	if err = root.MkdirAll(path.Dir(file), 0o750); err != nil {
		return fmt.Errorf("create folder: %w", err)
	}

	if err = root.WriteFile(file, data, 0o644); err != nil {
		return fmt.Errorf("save: %w", err)
	}

	return nil
}
