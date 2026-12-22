package vault

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/model"
)

// schema is the compiled note schemas and what the code asks of them.
type schema struct {
	compiled map[string]*jsonschema.Schema
	types    map[string]typeSchema
	stored   map[string]bool
	// inverses maps a derived name to its properties, such as "father and mother".
	inverses map[string]string
	// derivedFrom maps a derived name to the properties it is worked out from.
	derivedFrom map[string][]string
	// titles maps a property or a derived name to the label a page gives it.
	titles map[string]string
	dates  []string
	// chronology is the one chronology the notes' dates follow.
	chronology string
}

// typeSchema is what one note type's schema lists.
type typeSchema struct {
	// properties maps each property to the form a wrong value must take.
	properties map[string]string
	required   []string
}

// schemaFile is a note type's schema; properties is a node to keep its order.
type schemaFile struct {
	Required   []string  `yaml:"required"`
	Properties yaml.Node `yaml:"properties"`
}

// schemaProperty is one property's schema.
type schemaProperty struct {
	Ref   string `yaml:"$ref"`
	Title string `yaml:"title"`
	// Derived maps each derived name to its title, empty if no page shows it.
	Derived map[string]string `yaml:"x-derived"`
}

// commonFile is common.schema.yaml.
type commonFile struct {
	Defs map[string]struct {
		Description string `yaml:"description"`
		Const       string `yaml:"const"`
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

	common, err := readCommon()
	if err != nil {
		return schema{}, err
	}

	forms, err := common.forms()
	if err != nil {
		return schema{}, err
	}

	s := schema{
		compiled: map[string]*jsonschema.Schema{},
		types:    map[string]typeSchema{},
		stored:   map[string]bool{},
		inverses: map[string]string{},
		titles:   map[string]string{},

		chronology: common.Defs["chronology"].Const,
	}

	if s.chronology == "" {
		return schema{}, fmt.Errorf("%w: %s: chronology has no const", errSchema, commonSchema)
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

		data, err := model.SchemaFiles.ReadFile(name)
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
			s.titles[property] = p.Title

			if p.Ref == timeRef && !slices.Contains(s.dates, property) {
				s.dates = append(s.dates, property)
			}

			for _, d := range slices.Sorted(maps.Keys(p.Derived)) {
				if title, ok := s.titles[d]; ok && title != p.Derived[d] {
					return schema{}, fmt.Errorf("%w: %q has two titles, %q and %q", errSchema, d, title, p.Derived[d])
				}

				s.titles[d] = p.Derived[d]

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

		from := derivedFrom[d]
		last := len(from) - 1

		s.inverses[d] = strings.Join(slices.DeleteFunc([]string{strings.Join(from[:last], ", "), from[last]},
			func(part string) bool { return part == "" }), " and ")
	}

	s.derivedFrom = derivedFrom

	return s, nil
}

// readCommon reads the value types the note schemas share.
func readCommon() (commonFile, error) {
	var file commonFile

	data, err := model.SchemaFiles.ReadFile(commonSchema)
	if err != nil {
		return file, fmt.Errorf("%w: %w", errSchema, err)
	}

	if err := yaml.Unmarshal(data, &file); err != nil {
		return file, fmt.Errorf("%w: %s: %w", errSchema, commonSchema, err)
	}

	return file, nil
}

// forms maps each value type's $ref to its description, as a form such as
// `a link, such as "[[terah]]"`.
func (file commonFile) forms() (map[string]string, error) {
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

// problems reports how a note's properties break its type's schema.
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

// valueProblems reports, sorted, each property not yet done whose value the
// schema refuses.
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

	return append(messages, dependencyProblems(invalid, s.compiled[noteType])...)
}

// dependencyProblems reports a property that needs another, or excludes it, as
// a schema's dependentRequired and dependentSchemas give it: a date needs its
// chronology, and a point_in_time excludes a start_time.
func dependencyProblems(err *jsonschema.ValidationError, sch *jsonschema.Schema) []string {
	var messages []string

	if k, ok := err.ErrorKind.(*kind.DependentRequired); ok {
		return []string{fmt.Sprintf("has %s, so it needs %s", k.Prop, strings.Join(k.Missing, " and "))}
	}

	if _, property, ok := strings.Cut(err.SchemaURL, "#/dependentSchemas/"); ok {
		property, _, _ = strings.Cut(property, "/")

		if _, ok := err.ErrorKind.(*kind.Not); ok {
			return []string{fmt.Sprintf("has %s, so it cannot have %s", property,
				strings.Join(required(sch.DependentSchemas[property].Not), " or "))}
		}

		return []string{fmt.Sprintf("has %s, so it needs %s", property, strings.Join(missing(err), " or "))}
	}

	for _, cause := range err.Causes {
		messages = append(messages, dependencyProblems(cause, sch)...)
	}

	return messages
}

// required lists the properties a schema, or any of its anyOf, requires, such
// as "an empty coordinate_location" for one it requires to be empty.
func required(sch *jsonschema.Schema) []string {
	names := slices.Clone(sch.Required)
	for i, name := range names {
		if p := sch.Properties[name]; p != nil && p.MaxItems != nil && *p.MaxItems == 0 {
			names[i] = "an empty " + name
		}
	}

	for _, branch := range sch.AnyOf {
		names = append(names, required(branch)...)
	}

	return names
}

// missing lists the properties an error and its causes find missing.
func missing(err *jsonschema.ValidationError) []string {
	var names []string
	if r, ok := err.ErrorKind.(*kind.Required); ok {
		names = append(names, r.Missing...)
	}

	for _, cause := range err.Causes {
		names = append(names, missing(cause)...)
	}

	return names
}

// Stores reports whether a note of a type may store a property.
func Stores(noteType, property string) bool {
	_, ok := loaded.types[noteType].properties[property]

	return ok
}

// DerivedFrom returns the properties a derived name, such as children, is worked
// out from, or none if the schemas do not name it.
func DerivedFrom(name string) []string {
	return slices.Clone(loaded.derivedFrom[name])
}

// Title returns the label a page gives a property or a derived name, such as
// "Born in", or "" if the schemas give none.
func Title(name string) string {
	return loaded.titles[name]
}

// Chronology returns the chronology the notes' dates follow, "traditional".
func Chronology() string {
	return loaded.chronology
}

// IsDate reports whether a property holds a date.
func IsDate(property string) bool {
	return slices.Contains(loaded.dates, property)
}
