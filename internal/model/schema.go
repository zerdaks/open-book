package model

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

type Schemas struct {
	Common  CommonSchema
	Chapter ChapterSchema
	Person  PersonSchema
	Place   PlaceSchema
	Group   GroupSchema
	Event   EventSchema
	Period  PeriodSchema
	Border  BorderSchema
}

var errSchema = errors.New("note schemas")

var validate = newValidator()

// newValidator returns a validator that names a key as the file does.
func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())

	// The validator cannot compare structs, so it compares links by their note.
	v.RegisterCustomTypeFunc(func(link reflect.Value) any { return link.FieldByName("Note").String() }, Link{})

	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		key, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")

		return key
	})

	return v
}

// LoadSchemas reads and checks every schema file.
func LoadSchemas(fsys fs.FS) (*Schemas, error) {
	var s Schemas

	files := []struct {
		name string
		into any
		head *Head
	}{
		{"common", &s.Common, nil},
		{"chapter", &s.Chapter, &s.Chapter.Head},
		{"person", &s.Person, &s.Person.Head},
		{"place", &s.Place, &s.Place.Head},
		{"group", &s.Group, &s.Group.Head},
		{"event", &s.Event, &s.Event.Head},
		{"period", &s.Period, &s.Period.Head},
		{"border", &s.Border, &s.Border.Head},
	}

	compiler := jsonschema.NewCompiler()

	for _, f := range files {
		name := f.name + ".schema.yaml"

		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errSchema, err)
		}

		if err := loadSchema(compiler, name, data, f.into); err != nil {
			return nil, err
		}
	}

	// After every file is added, since one refers to another.
	for _, f := range files {
		compiled, err := compiler.Compile(f.name + ".schema.yaml")
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errSchema, err)
		}

		if f.head != nil {
			f.head.compiled = compiled
		}
	}

	return &s, nil
}

// loadSchema loads one schema file into its struct and adds it to the compiler.
func loadSchema(compiler *jsonschema.Compiler, name string, data []byte, into any) error {
	var file any
	if err := decode(data, &file); err != nil {
		return fmt.Errorf("%w: %s: %w", errSchema, name, err)
	}

	if err := decode(data, into); err != nil {
		return fmt.Errorf("%w: %s: %w", errSchema, name, err)
	}

	if err := validate.Struct(into); err != nil {
		return fmt.Errorf("%w: %s: %w", errSchema, name, err)
	}

	if err := compiler.AddResource(name, file); err != nil {
		return fmt.Errorf("%w: %s: %w", errSchema, name, err)
	}

	return nil
}

// decode reads one YAML document and refuses unknown keys.
func decode(data []byte, into any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("decoding: %w", err)
	}

	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return errors.New("has more than one document")
	}

	return nil
}
