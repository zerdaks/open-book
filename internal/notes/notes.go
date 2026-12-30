// Package notes loads the vault and follows its links.
package notes

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/relations"
)

// namedLink finds a link in a note's properties, such as "[[benjamin-land|Benjamin (land)]]".
// Links to verses, and links in a chapter's text, which have no quotes, are left out.
var namedLink = regexp.MustCompile(`"\[\[([a-z0-9-]+)\|([^\]]+)\]\]"`)

// Notes holds every note by its file name, such as "abraham".
type Notes struct {
	Chapters map[string]model.Chapter
	People   map[string]model.Person
	Places   map[string]model.Place
	Groups   map[string]model.Group
	Events   map[string]model.Event
	Periods  map[string]model.Period
	Borders  map[string]model.Border

	Names map[string]string // the name that links show for each note, even one that is not in the vault yet

	Relations relations.Relations // set by the caller, since it is not in the vault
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

// Check checks one note, by its path, such as "people/abraham.md".
func Check(schemas *model.Schemas, file string, data []byte) error {
	if err := newNotes().add(schemas, newNoteFile(file), data); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}

	return nil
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
		Names:    map[string]string{},
	}
}

// add leaves out a note that is in none of these folders.
func (n *Notes) add(schemas *model.Schemas, note noteFile, data []byte) error {
	for _, link := range namedLink.FindAllSubmatch(data, -1) {
		n.Names[string(link[1])] = string(link[2])
	}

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
