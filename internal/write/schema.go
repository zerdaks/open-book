package write

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/vault"
)

//go:embed decisions.yaml
var decisionsSchema []byte

// schema is decisions.yaml, the form of a decisions file.
type schema struct {
	Sections   map[string]noteType   `yaml:"sections"`
	Forms      map[string]*valueForm `yaml:"forms"`
	Fields     map[string]fieldRule  `yaml:"fields"`
	NeedsOneOf []string              `yaml:"needs_one_of"`
	Verses     string                `yaml:"links"`
	Skip       string                `yaml:"skip"`
}

// valueForm is a form a field's value must match.
type valueForm struct {
	Pattern string `yaml:"pattern"`
	Message string `yaml:"message"`

	re *regexp.Regexp
}

// fieldRule is one field of an entity's decisions.
type fieldRule struct {
	// In lists the sections that may have the field, every one if empty.
	In          []string `yaml:"in"`
	Refused     string   `yaml:"refused"`
	Form        string   `yaml:"form"`
	Needs       []string `yaml:"needs"`
	Description string   `yaml:"description"`
}

// entityFields lists the fields of entityDecision, as a decisions file names
// them.
var entityFields = []string{
	"theographic_id", "tipnr_id", "openbible", "site", "wikipedia", "verses", "wikidata", "certainty",
	"said_to_be_the_same_as", "choose",
}

var errSchema = errors.New("decisions.yaml")

// decisionsForm cannot fail once its test passes.
var decisionsForm = mustLoadSchema(decisionsSchema)

func mustLoadSchema(data []byte) *schema {
	s, err := loadSchema(data)
	if err != nil {
		panic(err)
	}

	return s
}

// loadSchema reads decisions.yaml, refusing what does not fit the decisions
// the code reads.
func loadSchema(data []byte) (*schema, error) {
	var s schema

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err := decoder.Decode(&s); err != nil {
		return nil, fmt.Errorf("%w: %w", errSchema, err)
	}

	for section, kind := range s.Sections {
		if folders[kind] != section {
			return nil, fmt.Errorf("%w: section %q is not the folder of %q notes", errSchema, section, kind)
		}
	}

	if len(s.Sections) != len(folders) {
		return nil, fmt.Errorf("%w: sections must list %d note types", errSchema, len(folders))
	}

	for name, form := range s.Forms {
		re, err := regexp.Compile(form.Pattern)
		if err != nil || form.Pattern == "" || form.Message == "" {
			return nil, fmt.Errorf("%w: form %q needs a valid pattern and a message", errSchema, name)
		}

		form.re = re
	}

	for _, name := range entityFields {
		if _, ok := s.Fields[name]; !ok {
			return nil, fmt.Errorf("%w: field %q is missing", errSchema, name)
		}
	}

	for name, rule := range s.Fields {
		if err := s.checkField(name, rule); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", errSchema, name, err)
		}
	}

	for _, name := range s.NeedsOneOf {
		if !slices.Contains(entityFields, name) {
			return nil, fmt.Errorf("%w: needs_one_of: unknown field %q", errSchema, name)
		}
	}

	return &s, nil
}

// checkField reports a field the code does not read, or a rule that names an
// unknown section, form or field.
func (s *schema) checkField(name string, rule fieldRule) error {
	if !slices.Contains(entityFields, name) {
		return errors.New("unknown field")
	}

	for _, section := range rule.In {
		if _, ok := s.Sections[section]; !ok {
			return fmt.Errorf("unknown section %q", section)
		}
	}

	if (len(rule.In) > 0) != (rule.Refused != "") {
		return errors.New("in and refused go together")
	}

	if rule.Form != "" && s.Forms[rule.Form] == nil {
		return fmt.Errorf("unknown form %q", rule.Form)
	}

	for _, needed := range rule.Needs {
		if !slices.Contains(entityFields, needed) {
			return fmt.Errorf("needs unknown field %q", needed)
		}
	}

	return nil
}

// values returns what an entity's decisions give a field: its IDs or value,
// or the properties it chooses.
func (d entityDecision) values(field string) []string {
	var one string

	switch field {
	case "theographic_id":
		return d.Theographic
	case "verses":
		return d.Passage
	case "choose":
		return sortedKeys(d.Choose)
	case "said_to_be_the_same_as":
		return d.SameAs
	case "tipnr_id":
		one = d.TIPNR
	case "openbible":
		one = d.OpenBible
	case "site":
		one = d.Site
	case "wikipedia":
		one = d.Wikipedia
	case "wikidata":
		one = d.Wikidata
	case "certainty":
		one = d.Certainty
	}

	if one == "" {
		return nil
	}

	return []string{one}
}

// check reports the first way an entity's decisions break the form of
// decisions.yaml, as a fail message.
func (s *schema) check(e *entity) string {
	section := folders[e.kind]

	if !slices.ContainsFunc(s.NeedsOneOf, func(f string) bool { return len(e.values(f)) > 0 }) {
		last := len(s.NeedsOneOf) - 1

		return "has no " + strings.Join(append(
			[]string{strings.Join(s.NeedsOneOf[:last], ", ")}, s.NeedsOneOf[last]), " or ")
	}

	for _, name := range sortedKeys(s.Fields) {
		rule, values := s.Fields[name], e.values(name)
		if len(values) == 0 {
			continue
		}

		if len(rule.In) > 0 && !slices.Contains(rule.In, section) {
			return fmt.Sprintf("is a %s: %s", e.kind, rule.Refused)
		}

		for _, needed := range rule.Needs {
			if len(e.values(needed)) == 0 {
				return fmt.Sprintf("has %s but no %s", name, needed)
			}
		}

		if form := s.Forms[rule.Form]; form != nil {
			for _, v := range values {
				if !form.re.MatchString(v) {
					return fmt.Sprintf("has %s %q, which is not %s", name, v, form.Message)
				}
			}
		}
	}

	for _, property := range e.values("choose") {
		if !vault.Stores(string(e.kind), property) {
			return fmt.Sprintf("chooses %s, which is not a choice for a %s", property, e.kind)
		}
	}

	return ""
}
