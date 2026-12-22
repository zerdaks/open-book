package vault

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"go.yaml.in/yaml/v3"
)

// Schema is a JSON Schema in YAML that sits beside the code reading what it
// checks, such as the form of a decisions file. It may refer to the note
// schemas' value types, such as common.schema.yaml#/$defs/item-id.
type Schema struct {
	compiled *jsonschema.Schema
	// forms maps a described definition, such as common.schema.yaml#/$defs/item-id,
	// to the form a wrong value must take.
	forms map[string]string
}

// SchemaProblem is a way a value breaks a schema.
type SchemaProblem struct {
	// Path holds the keys of what the problem is about, such as
	// [people Lot] for an entity of a decisions file, or none for the whole.
	Path []string
	// Message says what is wrong, such as "has wikipedia but no verses".
	Message string
}

var errForeignSchema = errors.New("schema")

// NewSchema compiles a schema named name, such as decisions.schema.yaml.
func NewSchema(name string, data []byte) (*Schema, error) {
	compiler, err := newCompiler()
	if err != nil {
		return nil, err
	}

	var doc map[string]any
	if unmarshalErr := yaml.Unmarshal(data, &doc); unmarshalErr != nil {
		return nil, fmt.Errorf("%w: %s: %w", errForeignSchema, name, unmarshalErr)
	}

	if addErr := compiler.AddResource(name, doc); addErr != nil {
		return nil, fmt.Errorf("%w: %s: %w", errForeignSchema, name, addErr)
	}

	compiled, err := compiler.Compile(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %w", errForeignSchema, name, err)
	}

	docs, err := schemaDocs()
	if err != nil {
		return nil, err
	}

	docs[name] = doc

	s := &Schema{compiled: compiled, forms: map[string]string{}}

	for file, d := range docs {
		defs, _ := d["$defs"].(map[string]any)
		for def, body := range defs {
			if description, _ := body.(map[string]any)["description"].(string); description != "" {
				s.forms[file+"#/$defs/"+def] = form(description)
			}
		}
	}

	return s, nil
}

// form turns a description, such as "An item ID, such as Q9181.", into the
// form a wrong value must take: "an item ID, such as Q9181".
func form(description string) string {
	f := strings.TrimSuffix(strings.TrimSpace(description), ".")

	return strings.ToLower(f[:1]) + f[1:]
}

// Problems reports how a YAML document breaks the schema, sorted by path.
func (s *Schema) Problems(data []byte) ([]SchemaProblem, error) {
	var doc any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%w: %w", errForeignSchema, err)
	}

	if doc == nil {
		doc = map[string]any{}
	}

	var invalid *jsonschema.ValidationError
	if !errors.As(s.compiled.Validate(jsonValue(doc)), &invalid) {
		return nil, nil
	}

	problems := s.problems(invalid, doc)
	slices.SortStableFunc(problems, func(x, y SchemaProblem) int {
		return strings.Compare(strings.Join(x.Path, "\x00"), strings.Join(y.Path, "\x00"))
	})

	return slices.CompactFunc(problems, func(x, y SchemaProblem) bool {
		return slices.Equal(x.Path, y.Path) && x.Message == y.Message
	}), nil
}

// keyText writes a YAML map's key as JSON's, an empty one as "".
func keyText(k any) string {
	if k == nil {
		return ""
	}

	return fmt.Sprint(k)
}

// jsonValue turns YAML's maps, whose keys may be numbers, into JSON's.
func jsonValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, item := range t {
			out[k] = jsonValue(item)
		}

		return out
	case map[any]any:
		out := make(map[string]any, len(t))
		for k, item := range t {
			out[keyText(k)] = jsonValue(item)
		}

		return out
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = jsonValue(item)
		}

		return out
	default:
		return v
	}
}

// problems turns a validation error and its causes into problems.
func (s *Schema) problems(err *jsonschema.ValidationError, doc any) []SchemaProblem {
	at := err.InstanceLocation

	switch k := err.ErrorKind.(type) {
	case *kind.AdditionalProperties:
		return []SchemaProblem{{at, "cannot have " + strings.Join(k.Properties, " or ")}}
	case *kind.Required:
		return []SchemaProblem{{at, "has no " + list(k.Missing, "or")}}
	case *kind.DependentRequired:
		return []SchemaProblem{{at, fmt.Sprintf("has %s but no %s", k.Prop, list(k.Missing, "and"))}}
	case *kind.PropertyNames:
		return []SchemaProblem{{at, fmt.Sprintf("has the key %q, which is not %s", k.Property, s.formIn(err))}}
	case *kind.FalseSchema:
		owner, property := at[:len(at)-1], at[len(at)-1]
		if _, given, ok := strings.Cut(err.SchemaURL, "/dependentSchemas/"); ok {
			given, _, _ = strings.Cut(given, "/")

			return []SchemaProblem{{owner, fmt.Sprintf("has %s, so it cannot have %s", given, property)}}
		}

		return []SchemaProblem{{owner, "cannot have " + property}}
	case *kind.AnyOf:
		if missing := missing(err); len(missing) == len(err.Causes) && len(missing) > 0 {
			return []SchemaProblem{{at, "has no " + list(missing, "or")}}
		}
	}

	if !isGroup(err.ErrorKind) {
		if f := s.formAt(err.SchemaURL); f != "" && len(at) == 0 {
			return []SchemaProblem{{nil, "the file must be " + f}}
		} else if f != "" {
			return []SchemaProblem{s.formProblem(at, f, doc)}
		}
	}

	if len(err.Causes) == 0 {
		return []SchemaProblem{{at, err.Error()}}
	}

	var problems []SchemaProblem
	for _, cause := range err.Causes {
		problems = append(problems, s.problems(cause, doc)...)
	}

	return problems
}

// formIn returns the first form of a described definition among an error's
// causes.
func (s *Schema) formIn(err *jsonschema.ValidationError) string {
	if f := s.formAt(err.SchemaURL); f != "" {
		return f
	}

	for _, cause := range err.Causes {
		if f := s.formIn(cause); f != "" {
			return f
		}
	}

	return err.Error()
}

// isGroup reports an error that only gathers others.
func isGroup(k jsonschema.ErrorKind) bool {
	switch k.(type) {
	case *kind.Group, *kind.Schema, *kind.Reference:
		return true
	default:
		return false
	}
}

// formAt returns the form of the described definition a schema location is,
// such as file:///…/common.schema.yaml#/$defs/item-id, or "".
func (s *Schema) formAt(url string) string {
	file, fragment, _ := strings.Cut(url, "#")
	file = file[strings.LastIndex(file, "/")+1:]

	return s.forms[file+"#"+fragment]
}

// formProblem reports the value at a location, which is not in its form, on
// the property that holds it: [people Lot certainty] gives the problem
// `has certainty "sure", which is not …` on [people Lot]. A whole entry of the
// document, or of a list in it, gets "must be …" on itself.
func (s *Schema) formProblem(at []string, f string, doc any) SchemaProblem {
	i := len(at) - 1
	for i > 0 && isIndex(at[i]) {
		i--
	}

	if i == 0 {
		return SchemaProblem{at, "must be " + f}
	}

	return SchemaProblem{at[:i], fmt.Sprintf("has %s %s, which is not %s", at[i], show(valueAt(doc, at)), f)}
}

func isIndex(key string) bool {
	_, err := strconv.Atoi(key)

	return err == nil
}

// valueAt returns the value at a location in a YAML document.
func valueAt(doc any, at []string) any {
	for _, key := range at {
		switch t := doc.(type) {
		case map[string]any:
			doc = t[key]
		case map[any]any:
			for k, v := range t {
				if keyText(k) == key {
					doc = v
				}
			}
		case []any:
			i, _ := strconv.Atoi(key)
			doc = t[i]
		}
	}

	return doc
}

// show writes a value as a problem quotes it: text in quotes, a list in
// brackets.
func show(v any) string {
	if text, ok := v.(string); ok {
		return strconv.Quote(text)
	}

	if items, ok := v.([]any); ok {
		parts := make([]string, len(items))
		for i, item := range items {
			parts[i] = show(item)
		}

		return "[" + strings.Join(parts, ", ") + "]"
	}

	return fmt.Sprint(v)
}

// list joins names as a sentence does: "a, b or c".
func list(names []string, conjunction string) string {
	last := len(names) - 1
	if last < 1 {
		return strings.Join(names, "")
	}

	return strings.Join(names[:last], ", ") + " " + conjunction + " " + names[last]
}
