package vault

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

// schema is the note schemas, compiled once, and what the code asks of them.
type schema struct {
	// compiled holds each note type's schema.
	compiled map[string]*jsonschema.Schema
	types    map[string]typeSchema
	// stored holds every property some note type stores.
	stored map[string]bool
	// inverses maps a derived name to its properties, such as "father and mother".
	inverses map[string]string
	dates    []string
}

// typeSchema is what one note type's schema lists.
type typeSchema struct {
	// properties maps each property to the form a wrong value is told to take,
	// the description of its value type in common.schema.yaml, or "" for a
	// property whose value type is its own.
	properties map[string]string
	required   []string
}

// schemaFile is the part of a note type's schema the loader reads by name;
// properties is read as a node to keep its order, which a map loses.
type schemaFile struct {
	Required   []string  `yaml:"required"`
	Properties yaml.Node `yaml:"properties"`
}

// schemaProperty is the part of one property's schema the loader reads.
type schemaProperty struct {
	Ref     string   `yaml:"$ref"`
	Derived []string `yaml:"x-derived"`
}

// commonFile is the part of common.schema.yaml the loader reads.
type commonFile struct {
	Defs map[string]struct {
		Description string `yaml:"description"`
	} `yaml:"$defs"`
}

const (
	commonSchema = "common.schema.yaml"
	timeRef      = commonSchema + "#/$defs/time"
)

var errSchema = errors.New("note schemas")

// loaded cannot fail once its test passes.
var loaded = mustLoadSchema()

func mustLoadSchema() schema {
	s, err := loadSchema()
	if err != nil {
		panic(err)
	}

	return s
}

// loadSchema compiles each note type's schema and reads its properties.
func loadSchema() (schema, error) {
	compiler, err := newCompiler()
	if err != nil {
		return schema{}, err
	}

	forms, err := readForms()
	if err != nil {
		return schema{}, err
	}

	s := schema{
		compiled: map[string]*jsonschema.Schema{},
		types:    map[string]typeSchema{},
		stored:   map[string]bool{},
		inverses: map[string]string{},
	}

	derivedFrom := map[string][]string{}

	var derivedOrder []string

	for _, noteType := range allTypes {
		name := noteType + ".schema.yaml"

		compiled, err := compiler.Compile(name)
		if err != nil {
			return schema{}, fmt.Errorf("%w: %s: %w", errSchema, name, err)
		}

		s.compiled[noteType] = compiled

		data, err := schemaFiles.ReadFile(name)
		if err != nil {
			return schema{}, fmt.Errorf("%w: %s: %w", errSchema, name, err)
		}

		var file schemaFile
		if err := yaml.Unmarshal(data, &file); err != nil {
			return schema{}, fmt.Errorf("%w: %s: %w", errSchema, name, err)
		}

		t := typeSchema{properties: map[string]string{}, required: file.Required}

		for i := 0; i+1 < len(file.Properties.Content); i += 2 {
			property := file.Properties.Content[i].Value

			var p schemaProperty
			if err := file.Properties.Content[i+1].Decode(&p); err != nil {
				return schema{}, fmt.Errorf("%w: %s: %s: %w", errSchema, name, property, err)
			}

			t.properties[property] = forms[p.Ref]
			s.stored[property] = true

			if p.Ref == timeRef && !slices.Contains(s.dates, property) {
				s.dates = append(s.dates, property)
			}

			for _, d := range p.Derived {
				if derivedFrom[d] == nil {
					derivedOrder = append(derivedOrder, d)
				}

				if !slices.Contains(derivedFrom[d], property) {
					derivedFrom[d] = append(derivedFrom[d], property)
				}
			}
		}

		s.types[noteType] = t
	}

	for _, d := range derivedOrder {
		if s.stored[d] {
			return schema{}, fmt.Errorf("%w: %q is a property, so it cannot be derived", errSchema, d)
		}

		s.inverses[d] = strings.Join(derivedFrom[d], " and ")
	}

	return s, nil
}

// readForms maps each value type's $ref to the form a wrong value is told to
// take: its description, such as `a link, such as "[[terah]]"`.
func readForms() (map[string]string, error) {
	data, err := schemaFiles.ReadFile(commonSchema)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errSchema, err)
	}

	var file commonFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%w: %s: %w", errSchema, commonSchema, err)
	}

	forms := map[string]string{}

	for name, def := range file.Defs {
		form := strings.TrimSuffix(def.Description, ".")
		if form == "" {
			return nil, fmt.Errorf("%w: %s: %s has no description", errSchema, commonSchema, name)
		}

		forms[commonSchema+"#/$defs/"+name] = strings.ToLower(form[:1]) + form[1:]
	}

	return forms, nil
}

// problems reports how a note's properties break its type's schema: unknown,
// misplaced, derived and missing properties, and values of the wrong form.
func (s schema) problems(noteType string, properties map[string]any) []string {
	t := s.types[noteType]

	var messages []string

	names := make([]string, 0, len(properties))
	for name := range properties {
		names = append(names, name)
	}

	sort.Strings(names)

	done := map[string]bool{}

	for _, name := range names {
		if _, ok := t.properties[name]; ok {
			continue
		}

		done[name] = true

		switch {
		case s.inverses[name] != "":
			messages = append(messages, fmt.Sprintf("%q is the inverse of %s: it is derived, never stored", name, s.inverses[name]))
		case s.stored[name]:
			messages = append(messages, fmt.Sprintf("property %q is not stored in a %s note", name, noteType))
		default:
			messages = append(messages, fmt.Sprintf("unknown property %q", name))
		}
	}

	required := slices.Sorted(slices.Values(t.required))
	for _, name := range required {
		if isEmpty(properties[name]) {
			done[name] = true

			messages = append(messages, fmt.Sprintf("missing required property %q", name))
		}
	}

	if got, ok := properties["instance_of"].(string); ok && !done["instance_of"] && got != noteType {
		done["instance_of"] = true

		messages = append(messages, fmt.Sprintf("instance_of is %q, but the note is in the folder for %s notes", got, noteType))
	}

	return append(messages, s.valueProblems(noteType, properties, done)...)
}

// valueProblems reports each property whose value the schema refuses, once,
// sorted, leaving out the properties already reported.
func (s schema) valueProblems(noteType string, properties map[string]any, done map[string]bool) []string {
	var invalid *jsonschema.ValidationError
	if !errors.As(s.compiled[noteType].Validate(properties), &invalid) {
		return nil
	}

	found := map[string]string{}

	for _, unit := range invalid.BasicOutput().Errors {
		name, _, _ := strings.Cut(strings.TrimPrefix(unit.InstanceLocation, "/"), "/")
		if unit.Error == nil || name == "" || done[name] {
			continue
		}

		if _, ok := found[name]; ok {
			continue
		}

		if form := s.types[noteType].properties[name]; form != "" {
			found[name] = fmt.Sprintf("%q must be %s", name, form)
		} else {
			found[name] = fmt.Sprintf("%q: %s", name, unit.Error)
		}
	}

	messages := make([]string, 0, len(found))
	for _, name := range slices.Sorted(maps.Keys(found)) {
		messages = append(messages, found[name])
	}

	return messages
}

// Stores reports whether a note of a type may store a property.
func Stores(noteType, property string) bool {
	_, ok := loaded.types[noteType].properties[property]

	return ok
}

// IsDate reports whether a property holds a date.
func IsDate(property string) bool {
	return slices.Contains(loaded.dates, property)
}
