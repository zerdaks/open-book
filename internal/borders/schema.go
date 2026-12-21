// Package borders writes the border notes of a chapter from its borders file,
// agent/borders/<book>-<chapter>.yaml.
package borders

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

//go:embed borders.yaml
var bordersSchema []byte

// schema is borders.yaml, the form of a borders file.
type schema struct {
	Regions string                `yaml:"regions"`
	Forms   map[string]*valueForm `yaml:"forms"`
	Fields  map[string]fieldRule  `yaml:"fields"`
}

// valueForm is a form each value of a field must match.
type valueForm struct {
	Pattern string `yaml:"pattern"`
	Message string `yaml:"message"`

	re *regexp.Regexp
}

// fieldRule is one field of a description.
type fieldRule struct {
	Form        string `yaml:"form"`
	Description string `yaml:"description"`
}

// descriptionFields lists the fields of a description, as a borders file names
// them, in the order problems give them.
var descriptionFields = []string{"verses", "border_places"}

var errSchema = errors.New("borders.yaml")

// bordersForm cannot fail once its test passes.
var bordersForm = mustLoadSchema(bordersSchema)

func mustLoadSchema(data []byte) *schema {
	s, err := loadSchema(data)
	if err != nil {
		panic(err)
	}

	return s
}

// loadSchema reads borders.yaml, refusing what does not fit the descriptions
// the code reads.
func loadSchema(data []byte) (*schema, error) {
	var s schema

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	if err := decoder.Decode(&s); err != nil {
		return nil, fmt.Errorf("%w: %w", errSchema, err)
	}

	for name, form := range s.Forms {
		re, err := regexp.Compile(form.Pattern)
		if err != nil || form.Pattern == "" || form.Message == "" {
			return nil, fmt.Errorf("%w: form %q needs a valid pattern and a message", errSchema, name)
		}

		form.re = re
	}

	for _, name := range descriptionFields {
		if _, ok := s.Fields[name]; !ok {
			return nil, fmt.Errorf("%w: field %q is missing", errSchema, name)
		}
	}

	for name, rule := range s.Fields {
		if !slices.Contains(descriptionFields, name) {
			return nil, fmt.Errorf("%w: %s: unknown field", errSchema, name)
		}

		if s.Forms[rule.Form] == nil {
			return nil, fmt.Errorf("%w: %s: unknown form %q", errSchema, name, rule.Form)
		}
	}

	return &s, nil
}

// CheckShape reports every way a borders file breaks the form of borders.yaml,
// in the file's order. It checks only the file itself: whether its names are
// decided is checked against the decisions files.
func CheckShape(data []byte) []string {
	return bordersForm.checkShape(data)
}

func (s *schema) checkShape(data []byte) []string {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return []string{err.Error()}
	}

	if len(root.Content) == 0 {
		return []string{"the file is empty: a chapter that describes no border has no borders file"}
	}

	regions := root.Content[0]
	if regions.Kind != yaml.MappingNode {
		return []string{fmt.Sprintf("line %d: the file must map each region's readable name to its descriptions", regions.Line)}
	}

	var problems []string

	for i := 0; i < len(regions.Content); i += 2 {
		region, descriptions := regions.Content[i].Value, regions.Content[i+1]

		if descriptions.Kind != yaml.SequenceNode || len(descriptions.Content) == 0 {
			problems = append(problems, region+": must be a list of one or more descriptions")

			continue
		}

		for j, d := range descriptions.Content {
			for _, p := range s.checkDescription(d) {
				problems = append(problems, fmt.Sprintf("%s, description %d: %s", region, j+1, p))
			}
		}
	}

	return problems
}

// checkDescription reports a description's missing, unknown and misshapen
// fields.
func (s *schema) checkDescription(d *yaml.Node) []string {
	if d.Kind != yaml.MappingNode {
		return []string{"must have the fields " + strings.Join(descriptionFields, " and ")}
	}

	var problems []string

	values := map[string]*yaml.Node{}

	for i := 0; i < len(d.Content); i += 2 {
		name := d.Content[i].Value
		if _, ok := s.Fields[name]; !ok {
			problems = append(problems, fmt.Sprintf("unknown field %q", name))

			continue
		}

		values[name] = d.Content[i+1]
	}

	for _, name := range descriptionFields {
		value, ok := values[name]
		if !ok {
			problems = append(problems, fmt.Sprintf("missing %q", name))

			continue
		}

		form := s.Forms[s.Fields[name].Form]

		if value.Kind != yaml.SequenceNode || len(value.Content) == 0 {
			problems = append(problems, fmt.Sprintf("%q must be a list of one or more values, each %s", name, form.Message))

			continue
		}

		for _, item := range value.Content {
			if item.Kind != yaml.ScalarNode || !form.re.MatchString(item.Value) {
				problems = append(problems, fmt.Sprintf("%q has %q, which is not %s", name, item.Value, form.Message))
			}
		}
	}

	return problems
}
