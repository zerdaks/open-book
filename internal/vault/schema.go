package vault

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

//go:embed notes.yaml
var notesSchema []byte

// property is one property of notes.yaml.
type property struct {
	types    []string
	required bool
	value    valueKind
}

// valueKind is a form of property value, named in notes.yaml.
type valueKind string

const (
	// anyValue is left to the property's own check.
	anyValue         valueKind = "any"
	linkValue        valueKind = "link"
	linksValue       valueKind = "links"
	yearValue        valueKind = "year"
	coordinatesValue valueKind = "coordinates"
	confidenceValue  valueKind = "confidence"
	countValue       valueKind = "count"
	textsValue       valueKind = "texts"
	textValue        valueKind = "text"
	certaintyValue   valueKind = "certainty"
	itemIDValue      valueKind = "item_id"
)

// valueKinds lists the forms hasForm checks.
var valueKinds = []valueKind{
	linkValue, linksValue, yearValue, coordinatesValue, confidenceValue,
	countValue, textsValue, textValue, certaintyValue, itemIDValue,
}

// schema is notes.yaml, read into the tables the check uses.
type schema struct {
	properties map[string]property
	forms      map[valueKind]string
	// inverses maps a derived name to its properties, such as "father and mother".
	inverses map[string]string
	dates    []string
}

// schemaFile is notes.yaml as written.
type schemaFile struct {
	Forms      map[valueKind]string      `yaml:"forms"`
	Properties map[string]schemaProperty `yaml:"properties"`
}

// schemaOrder keeps the properties' order, which a map loses.
type schemaOrder struct {
	Properties yaml.Node `yaml:"properties"`
}

// schemaProperty is one property as written in notes.yaml.
type schemaProperty struct {
	StoredIn    []string  `yaml:"stored_in"`
	Required    bool      `yaml:"required"`
	Value       valueKind `yaml:"value"`
	Wikidata    []string  `yaml:"wikidata"`
	Derived     []string  `yaml:"derived"`
	Description string    `yaml:"description"`
}

var errSchema = errors.New("notes.yaml")

// loaded cannot fail once its test passes.
var loaded = mustLoadSchema(notesSchema)

var (
	properties = loaded.properties
	valueForms = loaded.forms
	inverses   = loaded.inverses
)

func mustLoadSchema(data []byte) schema {
	s, err := loadSchema(data)
	if err != nil {
		panic(err)
	}

	return s
}

// loadSchema reads notes.yaml, refusing what does not fit its form.
func loadSchema(data []byte) (schema, error) {
	var file schemaFile

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err := decoder.Decode(&file); err != nil {
		return schema{}, fmt.Errorf("%w: %w", errSchema, err)
	}

	s := schema{
		properties: map[string]property{},
		forms:      map[valueKind]string{},
		inverses:   map[string]string{},
	}

	for kind, message := range file.Forms {
		if !slices.Contains(valueKinds, kind) {
			return schema{}, fmt.Errorf("%w: unknown form %q", errSchema, kind)
		}

		s.forms[kind] = message
	}

	for _, kind := range valueKinds {
		if s.forms[kind] == "" {
			return schema{}, fmt.Errorf("%w: form %q has no message", errSchema, kind)
		}
	}

	var order schemaOrder
	if err := yaml.Unmarshal(data, &order); err != nil {
		return schema{}, fmt.Errorf("%w: %w", errSchema, err)
	}

	derivedFrom := map[string][]string{}

	var derivedOrder []string

	for i := 0; i < len(order.Properties.Content); i += 2 {
		name := order.Properties.Content[i].Value
		p := file.Properties[name]

		if err := p.check(); err != nil {
			return schema{}, fmt.Errorf("%w: %s: %w", errSchema, name, err)
		}

		s.properties[name] = property{types: p.StoredIn, required: p.Required, value: p.Value}

		if p.Value == yearValue {
			s.dates = append(s.dates, name)
		}

		for _, d := range p.Derived {
			if derivedFrom[d] == nil {
				derivedOrder = append(derivedOrder, d)
			}

			derivedFrom[d] = append(derivedFrom[d], name)
		}
	}

	for _, d := range derivedOrder {
		if _, ok := s.properties[d]; ok {
			return schema{}, fmt.Errorf("%w: %q is a property, so it cannot be derived", errSchema, d)
		}

		s.inverses[d] = strings.Join(derivedFrom[d], " and ")
	}

	return s, nil
}

// check reports a missing or unknown note type or form.
func (p schemaProperty) check() error {
	if len(p.StoredIn) == 0 {
		return errors.New("has no stored_in")
	}

	for _, t := range p.StoredIn {
		if !slices.Contains(allTypes, t) {
			return fmt.Errorf("unknown note type %q", t)
		}
	}

	if p.Value == "" {
		return errors.New("has no value")
	}

	if p.Value != anyValue && !slices.Contains(valueKinds, p.Value) {
		return fmt.Errorf("unknown form %q", p.Value)
	}

	for _, id := range p.Wikidata {
		if !wikidataProperty.MatchString(id) {
			return fmt.Errorf("wikidata %q is not a property ID, such as P22", id)
		}
	}

	return nil
}

// Stores reports whether a note of a type may store a property.
func Stores(noteType, property string) bool {
	p, ok := properties[property]

	return ok && slices.Contains(p.types, noteType)
}

// IsDate reports whether a property holds a date.
func IsDate(property string) bool {
	return slices.Contains(loaded.dates, property)
}
