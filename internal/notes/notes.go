// Package notes loads the vault, follows its links and checks that its notes agree.
package notes

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"strings"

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
}

// Load stops at the first bad note.
func Load(vault fs.FS) (*Notes, error) {
	schemas, err := model.LoadSchemas(model.SchemaFiles)
	if err != nil {
		return nil, fmt.Errorf("loading schemas: %w", err)
	}

	notes := &Notes{
		Chapters: map[string]model.Chapter{},
		People:   map[string]model.Person{},
		Places:   map[string]model.Place{},
		Groups:   map[string]model.Group{},
		Events:   map[string]model.Event{},
		Periods:  map[string]model.Period{},
		Borders:  map[string]model.Border{},
	}

	files := map[string]string{} // by name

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

		note := newNoteFile(file, data)
		note.sameName = files[note.name]
		files[note.name] = file

		if err := note.validate(); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}

		if err := notes.add(schemas, note); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("loading notes: %w", err)
	}

	return notes, nil
}

func (n *Notes) add(schemas *model.Schemas, note noteFile) error {
	switch note.folder {
	case "bible":
		return n.addChapter(schemas.Chapter.Head, note)
	case "people":
		return addNote(n.People, schemas.Person.Head, note)
	case "places":
		return addNote(n.Places, schemas.Place.Head, note)
	case "groups":
		return addNote(n.Groups, schemas.Group.Head, note)
	case "events":
		return addNote(n.Events, schemas.Event.Head, note)
	case "periods":
		return addNote(n.Periods, schemas.Period.Head, note)
	case "borders":
		return addNote(n.Borders, schemas.Border.Head, note)
	}

	return errFolder
}

func (n *Notes) addChapter(schema model.Head, note noteFile) error {
	if err := addNote(n.Chapters, schema, note); err != nil {
		return err
	}

	chapter := n.Chapters[note.name]
	chapter.Text = readText(note.text)
	n.Chapters[note.name] = chapter

	if err := chapter.Text.Validate(); err != nil {
		return fmt.Errorf("text: %w", err)
	}

	return nil
}

func addNote[T any](notes map[string]T, schema model.Head, note noteFile) error {
	loaded, err := model.LoadNote[T](schema, note.properties)
	if err != nil {
		return fmt.Errorf("properties: %w", err)
	}

	notes[note.name] = *loaded

	return nil
}

// noteFile is a note's file, before it is loaded into its struct.
type noteFile struct {
	path       string // "people/abraham.md"
	folder     string // "people"
	name       string // "abraham"
	sameName   string // the path of another note with this name
	properties []byte // nil if they are not between two "---" lines
	text       []byte
}

func newNoteFile(file string, data []byte) noteFile {
	folder, _, _ := strings.Cut(file, "/")
	properties, text := split(data)

	return noteFile{
		path:       file,
		folder:     folder,
		name:       strings.TrimSuffix(path.Base(file), ".md"),
		properties: properties,
		text:       text,
	}
}

// split separates the properties, between "---" lines, from the text.
func split(data []byte) ([]byte, []byte) {
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))

	if !bytes.HasPrefix(data, []byte("---\n")) {
		return nil, data
	}

	// The last line may have no newline.
	properties, text, closed := bytes.Cut(append(data[len("---"):], '\n'), []byte("\n---\n"))
	if !closed {
		return nil, data
	}

	return properties, text
}
