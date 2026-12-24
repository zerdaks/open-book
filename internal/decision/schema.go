package decision

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

const schemaFile = "decisions.schema.yaml"

//go:embed decisions.schema.yaml
var schemaData []byte

var errSchema = errors.New("decisions schema")

// Schema checks a decisions file.
type Schema struct {
	compiled *jsonschema.Schema
}

var validate = newValidator()

// newValidator returns a validator that names a key as the file does.
func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())

	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		key, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")

		return key
	})

	return v
}

func LoadSchema() (*Schema, error) {
	var content any
	if err := decode(schemaData, &content); err != nil {
		return nil, fmt.Errorf("%w: %w", errSchema, err)
	}

	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemaFile, content); err != nil {
		return nil, fmt.Errorf("%w: %w", errSchema, err)
	}

	compiled, err := compiler.Compile(schemaFile)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errSchema, err)
	}

	return &Schema{compiled}, nil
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
