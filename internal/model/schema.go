package model

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

// Schemas holds the schema of each type of note.
type Schemas struct {
	Chapter Schema
	Person  Schema
	Place   Schema
	Group   Schema
	Event   Schema
	Period  Schema
	Border  Schema
	Work    Schema
	Claim   Schema
}

// Schema checks the notes of one type.
type Schema struct {
	compiled *jsonschema.Schema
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

// LoadSchemas reads the schema files.
func LoadSchemas(fsys fs.FS) (*Schemas, error) {
	compiler, err := newCompiler(fsys)
	if err != nil {
		return nil, err
	}

	var s Schemas

	schemas := map[string]*Schema{
		"chapter.schema.yaml": &s.Chapter,
		"person.schema.yaml":  &s.Person,
		"place.schema.yaml":   &s.Place,
		"group.schema.yaml":   &s.Group,
		"event.schema.yaml":   &s.Event,
		"period.schema.yaml":  &s.Period,
		"border.schema.yaml":  &s.Border,
		"work.schema.yaml":    &s.Work,
		"claim.schema.yaml":   &s.Claim,
	}

	for file, schema := range schemas {
		schema.compiled, err = compiler.Compile(file)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errSchema, err)
		}
	}

	return &s, nil
}

// newCompiler returns a compiler that has every schema file, since they refer to
// common.schema.yaml.
func newCompiler(fsys fs.FS) (*jsonschema.Compiler, error) {
	files, err := fs.Glob(fsys, "*.schema.yaml")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errSchema, err)
	}

	compiler := jsonschema.NewCompiler()

	for _, file := range files {
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errSchema, err)
		}

		var content any
		if err := decode(data, &content); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", errSchema, file, err)
		}

		if err := compiler.AddResource(file, content); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", errSchema, file, err)
		}
	}

	return compiler, nil
}

// decode reads the first YAML document and refuses unknown keys.
func decode(data []byte, into any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("decoding: %w", err)
	}

	return nil
}
