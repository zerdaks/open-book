// Package notes loads the vault and follows its links.
package notes

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/model"
)

// Notes holds every note by its file name, such as "abraham".
type Notes struct {
	Chapters map[string]model.Chapter
	People   map[string]model.Person
	Places   map[string]model.Place
	Groups   map[string]model.Group
	Events   map[string]model.Event
	Periods  map[string]model.Period
	Borders  map[string]model.Border

	// Sorted the first time they are needed, so the notes must not change after that.
	eventOrder, periodOrder []model.Link
}

// Load stops at the first bad note.
func Load(vault fs.FS) (*Notes, error) {
	schemas, err := model.LoadSchemas(model.SchemaFiles)
	if err != nil {
		return nil, fmt.Errorf("loading schemas: %w", err)
	}

	notes := newNotes()

	err = fs.WalkDir(vault, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() && file != "." && strings.HasPrefix(entry.Name(), ".") {
			return fs.SkipDir
		}

		if entry.IsDir() || path.Ext(file) != ".md" {
			return nil
		}

		data, err := fs.ReadFile(vault, file)
		if err != nil {
			return fmt.Errorf("reading note: %w", err)
		}

		if err := notes.add(schemas, newNoteFile(file), data); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("loading notes: %w", err)
	}

	return notes, nil
}

// Check stops at the first bad note, by path, such as "people/abraham.md".
func Check(files map[string][]byte) error {
	schemas, err := model.LoadSchemas(model.SchemaFiles)
	if err != nil {
		return fmt.Errorf("loading schemas: %w", err)
	}

	notes := newNotes()

	for _, file := range slices.Sorted(maps.Keys(files)) {
		if err := notes.add(schemas, newNoteFile(file), files[file]); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}

	return nil
}

// LoadChapter loads only the chapter's note, which is empty if there is none yet.
func LoadChapter(vault fs.FS, chapter bible.Chapter) (model.Chapter, error) {
	name := chapter.String()
	dash := strings.LastIndex(name, "-") // "1-samuel-3" is in "bible/1-samuel"
	file := "bible/" + name[:dash] + "/" + name + ".md"

	data, err := fs.ReadFile(vault, file)
	if errors.Is(err, fs.ErrNotExist) {
		return model.Chapter{}, nil
	} else if err != nil {
		return model.Chapter{}, fmt.Errorf("reading note: %w", err)
	}

	schemas, err := model.LoadSchemas(model.SchemaFiles)
	if err != nil {
		return model.Chapter{}, fmt.Errorf("loading schemas: %w", err)
	}

	note, err := model.LoadNote[model.Chapter](schemas.Chapter, data)
	if err != nil {
		return model.Chapter{}, fmt.Errorf("%s: %w", file, err)
	}

	return *note, nil
}

func newNotes() *Notes {
	return &Notes{
		Chapters: map[string]model.Chapter{},
		People:   map[string]model.Person{},
		Places:   map[string]model.Place{},
		Groups:   map[string]model.Group{},
		Events:   map[string]model.Event{},
		Periods:  map[string]model.Period{},
		Borders:  map[string]model.Border{},
	}
}

// add leaves out a note that is in none of these folders.
func (n *Notes) add(schemas *model.Schemas, note noteFile, data []byte) error {
	switch note.folder {
	case "bible":
		return addNote(n.Chapters, schemas.Chapter, note.name, data)
	case "people":
		return addNote(n.People, schemas.Person, note.name, data)
	case "places":
		return addNote(n.Places, schemas.Place, note.name, data)
	case "groups":
		return addNote(n.Groups, schemas.Group, note.name, data)
	case "events":
		return addNote(n.Events, schemas.Event, note.name, data)
	case "periods":
		return addNote(n.Periods, schemas.Period, note.name, data)
	case "borders":
		return addNote(n.Borders, schemas.Border, note.name, data)
	}

	return nil
}

func addNote[T any](notes map[string]T, schema model.Schema, name string, data []byte) error {
	note, err := model.LoadNote[T](schema, data)
	if err != nil {
		return err
	}

	notes[name] = *note

	return nil
}

type noteFile struct {
	folder string // "people"
	name   string // "abraham"
}

func newNoteFile(file string) noteFile {
	folder, _, _ := strings.Cut(file, "/")

	return noteFile{
		folder: folder,
		name:   strings.TrimSuffix(path.Base(file), ".md"),
	}
}
