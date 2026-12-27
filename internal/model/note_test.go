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
	data := bytes.Replace(readTestdata(t, "person.md"), []byte("---\n"), []byte("---\nnickname: Abe\n"), 1)

	_, err := LoadNote[Person](readSchemas(t).Person, data)
	require.ErrorContains(t, err, "nickname")
}

func TestLoadNote_Names(t *testing.T) {
	load := func(name string) error {
		_, err := LoadNote[Group](readSchemas(t).Group, []byte("---\naliases: ["+name+"]\ninstance_of: group\nsources: [TIPNR]\nwikidata: Q1\n---\n"))

		return err
	}

	require.NoError(t, load("Haran"))
	require.NoError(t, load("Haran (city)"))
	require.ErrorContains(t, load("Haran (city) north"), "aliases")
}

func TestLoadNote_File(t *testing.T) {
	tests := map[string]struct {
		file string
		want error
	}{
		"has properties":          {"Terah was 130.\n", errNoProperties},
		"properties are closed":   {"---\naliases:\n  - Terah\n", errNoProperties},
		"only chapters have text": {"---\n---\nTerah was 130.\n", errText},
	}

	for rule, test := range tests {
		t.Run(rule, func(t *testing.T) {
			_, err := LoadNote[Person](readSchemas(t).Person, []byte(test.file))
			require.ErrorIs(t, err, test.want)
		})
	}
}

func TestSaveNote_RealNotes(t *testing.T) {
	schemas := readSchemas(t)

	checkSaved[Chapter](t, schemas.Chapter, "bible/*")
	checkSaved[Person](t, schemas.Person, "people")
	checkSaved[Place](t, schemas.Place, "places")
	checkSaved[Group](t, schemas.Group, "groups")
	checkSaved[Event](t, schemas.Event, "events")
	checkSaved[Period](t, schemas.Period, "periods")
}

func checkSaved[T Chapter | Person | Place | Group | Event | Period | Border](t *testing.T, schema Schema, folder string) {
	t.Helper()

	vault := os.DirFS("../../vault")

	files, err := fs.Glob(vault, folder+"/*.md")
	require.NoError(t, err)
	require.NotEmpty(t, files, folder)

	for _, file := range files {
		data, err := fs.ReadFile(vault, file)
		require.NoError(t, err)

		note, err := LoadNote[T](schema, data)
		require.NoError(t, err, file)

		saved, err := SaveNote(*note)
		require.NoError(t, err, file)
		assert.Equal(t, string(data), string(saved), file)
	}
}

func TestSaveNote_Testdata(t *testing.T) {
	schemas := readSchemas(t)

	checkReloaded[Chapter](t, schemas.Chapter, "chapter.md")
	checkReloaded[Person](t, schemas.Person, "person.md")
	checkReloaded[Place](t, schemas.Place, "place.md")
	checkReloaded[Place](t, schemas.Place, "place-no-site.md")
	checkReloaded[Group](t, schemas.Group, "group.md")
	checkReloaded[Event](t, schemas.Event, "event.md")
	checkReloaded[Event](t, schemas.Event, "event-span.md")
	checkReloaded[Period](t, schemas.Period, "period.md")
	checkReloaded[Period](t, schemas.Period, "period-span.md")
	checkReloaded[Border](t, schemas.Border, "border.md")
}

func checkReloaded[T Chapter | Person | Place | Group | Event | Period | Border](t *testing.T, schema Schema, file string) {
	t.Helper()

	note, err := LoadNote[T](schema, readTestdata(t, file))
	require.NoError(t, err, file)

	saved, err := SaveNote(*note)
	require.NoError(t, err, file)

	reloaded, err := LoadNote[T](schema, saved)
	require.NoError(t, err, file)
	assert.Equal(t, note, reloaded, file)
}

func TestSaveNote_NewChapter(t *testing.T) {
	acts, isaiah := Link{Note: "acts-2", Verse: "v6", Text: "Acts 2:6"}, Link{Note: "isaiah-19", Verse: "v18", Text: "Isaiah 19:18"}
	chapter := Chapter{Aliases: Aliases{"Genesis 11"}, Text: ChapterText{Verses: []Verse{
		{Number: "1", ID: "v1", Text: "Now ==the whole world== of [[shinar|Shinar]]"},
		{Number: "2", ID: "v2"}, // left out of the BSB
	}}}

	const verses = `---
aliases:
  - Genesis 11
---

1 Now ==the whole world== of [[shinar|Shinar]] ^v1

2  ^v2
`

	saved, err := SaveNote(chapter)
	require.NoError(t, err)
	assert.Equal(t, verses, string(saved))

	chapter.Text.CrossReferences = []CrossReference{
		{Verse: "1", Link: acts, Score: new(24)}, {Verse: "1", Link: isaiah, Score: new(-2)}, {Verse: "2", Link: acts, Score: new(0)},
	}

	saved, err = SaveNote(chapter)
	require.NoError(t, err)
	assert.Equal(t, verses+`
## Cross-references

- Verse 1: [[acts-2#^v6|Acts 2:6]] (24), [[isaiah-19#^v18|Isaiah 19:18]] (-2)
- Verse 2: [[acts-2#^v6|Acts 2:6]] (0)
`, string(saved))

	loaded, err := LoadNote[Chapter](readSchemas(t).Chapter, saved)
	require.NoError(t, err)
	assert.Empty(t, loaded.Text.Verses[1].Text)
	assert.Equal(t, chapter.Text.CrossReferences, loaded.Text.CrossReferences)
}

func TestSaveNote_InstanceOf(t *testing.T) {
	checkInstanceOf(t, Person{}, "instance_of: person\n")
	checkInstanceOf(t, Place{}, "instance_of: place\n")
	checkInstanceOf(t, Group{}, "instance_of: group\n")
	checkInstanceOf(t, Event{}, "instance_of: event\n")
	checkInstanceOf(t, Period{}, "instance_of: period\n")
	checkInstanceOf(t, Border{}, "instance_of: border\n")
	checkInstanceOf(t, Chapter{Aliases: Aliases{"Genesis 11"}}, "aliases:\n  - Genesis 11\n")
}

func TestSaveNote_ShortName(t *testing.T) {
	const short = "aliases:\n  - Haran (city)\n  - Haran\ninstance_of"

	aliases := Aliases{"Haran (city)"}
	checkSavedContains(t, Person{Aliases: aliases}, short)
	checkSavedContains(t, Place{Aliases: aliases}, short)
	checkSavedContains(t, Group{Aliases: aliases}, short)
	checkSavedContains(t, Event{Aliases: aliases}, short)
	checkSavedContains(t, Period{Aliases: aliases}, short)

	checkSavedContains(t, Place{Aliases: Aliases{"Haran (city)", "Charran"}}, "- Haran (city)\n  - Haran\n  - Charran\ninstance_of")
	checkSavedContains(t, Place{Aliases: Aliases{"Haran (city)", "Charran", "Haran"}}, "- Haran (city)\n  - Charran\n  - Haran\ninstance_of")
	checkSavedContains(t, Place{Aliases: Aliases{"Shinar"}}, "aliases:\n  - Shinar\ninstance_of")
}

func TestSaveNote_Chronology(t *testing.T) {
	const chronology = "\nchronology: traditional\n"

	checkSavedContains(t, Person{DateOfBirth: -1996}, chronology)
	checkSavedContains(t, Person{DateOfDeath: -1821}, chronology)
	checkSavedContains(t, Event{PointInTime: -1996}, chronology)
	checkSavedContains(t, Event{StartTime: -1012, EndTime: -1005}, chronology)
	checkSavedContains(t, Period{PointInTime: -1996}, chronology)
	checkSavedContains(t, Period{StartTime: -2126, EndTime: -1921}, chronology)
}

func checkSavedContains[T Person | Place | Group | Event | Period](t *testing.T, note T, want string) {
	t.Helper()

	saved, err := SaveNote(note)
	require.NoError(t, err)
	assert.Contains(t, string(saved), want)
}

func checkInstanceOf[T Chapter | Person | Place | Group | Event | Period | Border](t *testing.T, note T, want string) {
	t.Helper()

	saved, err := SaveNote(note)
	require.NoError(t, err)
	assert.Equal(t, "---\n"+want+"---\n", string(saved))
}

func TestSaveNote_Border(t *testing.T) {
	border, err := LoadNote[Border](readSchemas(t).Border, readTestdata(t, "border.md"))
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
