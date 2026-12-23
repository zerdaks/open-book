package model

import (
	"io/fs"
	"os"
	"testing"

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
