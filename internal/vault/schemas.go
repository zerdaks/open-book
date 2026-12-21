package vault

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

// schemaFiles holds common.schema.yaml and one schema per note type, named after
// the type, such as person.schema.yaml.
//
//go:embed *.schema.yaml
var schemaFiles embed.FS

// schemaDocs reads every schema file, by file name.
func schemaDocs() (map[string]map[string]any, error) {
	names, err := fs.Glob(schemaFiles, "*.schema.yaml")
	if err != nil {
		return nil, fmt.Errorf("schemas: %w", err)
	}

	docs := make(map[string]map[string]any, len(names))

	for _, name := range names {
		data, err := schemaFiles.ReadFile(name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		var doc map[string]any
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		docs[name] = doc
	}

	return docs, nil
}

// newCompiler holds every schema file, ready to compile one with its $refs.
func newCompiler() (*jsonschema.Compiler, error) {
	docs, err := schemaDocs()
	if err != nil {
		return nil, err
	}

	compiler := jsonschema.NewCompiler()

	for name, doc := range docs {
		if err := compiler.AddResource(name, doc); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}

	return compiler, nil
}

// compileSchema compiles a schema file, or a part of one given by a fragment,
// such as common.schema.yaml#/$defs/item.
func compileSchema(ref string) (*jsonschema.Schema, error) {
	compiler, err := newCompiler()
	if err != nil {
		return nil, err
	}

	s, err := compiler.Compile(ref)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ref, err)
	}

	return s, nil
}
