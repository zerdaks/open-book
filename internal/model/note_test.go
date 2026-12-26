package model

import (
	"bytes"
	"io/fs"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the rules that compare two fields of a note.
func TestNoteRules(t *testing.T) {
	good := []any{
		Person{Father: Link{Note: "abraham"}, Mother: Link{Note: "sarah"}},
		Person{Mother: Link{Note: "sarah"}},
		Person{DateOfBirth: -200, DateOfDeath: -100},
		Person{DateOfBirth: -200},
		Person{DateOfDeath: -100},
		Event{StartTime: -200, EndTime: -200},
		Period{StartTime: -200, EndTime: -200},
	}
	for _, note := range good {
		require.NoError(t, validate.Struct(note))
	}

	bad := []any{
		Person{Father: Link{Note: "abraham"}, Mother: Link{Note: "abraham"}},
		Person{DateOfBirth: -100, DateOfDeath: -200},
		Event{StartTime: -100, EndTime: -200},
		Period{StartTime: -100, EndTime: -200},
	}
	for _, note := range bad {
		require.Error(t, validate.Struct(note), "%+v", note)
	}
}

func TestLoadNote_UnknownProperty(t *testing.T) {
	data := append(readTestdata(t, "person.yaml"), "\nnickname: Abe\n"...)

	_, err := LoadNote[Person](readSchemas(t).Person, data)
	require.ErrorContains(t, err, "nickname")
}

func TestLoadNote_Names(t *testing.T) {
	load := func(name string) error {
		_, err := LoadNote[Group](readSchemas(t).Group, []byte("aliases: ["+name+"]\ninstance_of: group\nsources: [TIPNR]\n"))

		return err
	}

	require.NoError(t, load("Haran"))
	require.NoError(t, load("Haran (city)"))
	require.ErrorContains(t, load("Haran (city) north"), "aliases")
}

func TestSaveNote_RealNotes(t *testing.T) {
	schemas := readSchemas(t)

	checkSaved[Person](t, schemas.Person, "people")
	checkSaved[Place](t, schemas.Place, "places")
	checkSaved[Group](t, schemas.Group, "groups")
	checkSaved[Event](t, schemas.Event, "events")
	checkSaved[Period](t, schemas.Period, "periods")
}

// checkSaved loads and saves every note in a vault folder, and compares each with its file.
func checkSaved[T Person | Place | Group | Event | Period | Border](t *testing.T, schema Schema, folder string) {
	t.Helper()

	vault := os.DirFS("../../vault")

	files, err := fs.Glob(vault, folder+"/*.md")
	require.NoError(t, err)
	require.NotEmpty(t, files, folder)

	for _, file := range files {
		data, err := fs.ReadFile(vault, file)
		require.NoError(t, err)

		note, err := LoadNote[T](schema, frontMatter(data))
		require.NoError(t, err, file)

		saved, err := SaveNote(*note)
		require.NoError(t, err, file)
		assert.Equal(t, string(data), string(saved), file)
	}
}

// the vault has no border yet, and no place without a site.
func TestSaveNote_Testdata(t *testing.T) {
	schemas := readSchemas(t)

	checkReloaded[Person](t, schemas.Person, "person.yaml")
	checkReloaded[Place](t, schemas.Place, "place.yaml")
	checkReloaded[Place](t, schemas.Place, "place-no-site.yaml")
	checkReloaded[Group](t, schemas.Group, "group.yaml")
	checkReloaded[Event](t, schemas.Event, "event.yaml")
	checkReloaded[Event](t, schemas.Event, "event-span.yaml")
	checkReloaded[Period](t, schemas.Period, "period.yaml")
	checkReloaded[Period](t, schemas.Period, "period-span.yaml")
	checkReloaded[Border](t, schemas.Border, "border.yaml")
}

// checkReloaded loads, saves and loads a note, and compares the two it loaded.
func checkReloaded[T Person | Place | Group | Event | Period | Border](t *testing.T, schema Schema, file string) {
	t.Helper()

	note, err := LoadNote[T](schema, readTestdata(t, file))
	require.NoError(t, err, file)

	saved, err := SaveNote(*note)
	require.NoError(t, err, file)

	reloaded, err := LoadNote[T](schema, frontMatter(saved))
	require.NoError(t, err, file)
	assert.Equal(t, note, reloaded, file)
}

func TestSaveNote_Border(t *testing.T) {
	border, err := LoadNote[Border](readSchemas(t).Border, readTestdata(t, "border.yaml"))
	require.NoError(t, err)

	saved, err := SaveNote(*border)
	require.NoError(t, err)
	assert.Equal(t, `---
aliases:
  - Canaan (Genesis 10:19)
instance_of: border
verses:
  - "[[genesis-10#^v19|Genesis 10:19]]"
border_of: "[[canaan]]"
border_places:
  - "[[sidon]]"
  - "[[gaza]]"
  - "[[sodom]]"
style: 2
sources:
  - Berean Standard Bible
---
`, string(saved))
}

// frontMatter returns what is between a note's "---" lines.
func frontMatter(note []byte) []byte {
	return bytes.TrimSuffix(bytes.TrimPrefix(note, []byte("---\n")), []byte("---\n"))
}

func readSchemas(t *testing.T) *Schemas {
	t.Helper()

	s, err := LoadSchemas(SchemaFiles)
	require.NoError(t, err)

	return s
}

func readTestdata(t *testing.T, file string) []byte {
	t.Helper()

	data, err := fs.ReadFile(os.DirFS("testdata"), file)
	require.NoError(t, err)

	return data
}
