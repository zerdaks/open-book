// Package decision holds the agent's decisions on a chapter, and the schema of their file.
package decision

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"

	"go.yaml.in/yaml/v3"
)

var errDecisions = errors.New("decisions")

// Decision holds the decisions file of one chapter. Each entry is held by its readable name,
// such as "Haran (city)".
type Decision struct {
	People  map[string]Person `yaml:"people"`
	Places  map[string]Place  `yaml:"places"`
	Groups  map[string]Group  `yaml:"groups"`
	Events  map[string]Event  `yaml:"events"`
	Periods map[string]Period `yaml:"periods"`
	Links   map[int][]Link    `yaml:"links"` // by verse number
	Skip    map[string]Skip   `yaml:"skip"`  // by source ID
}

// Load reads one decisions file, which is empty if the chapter names nobody. It
// checks the schema first, since YAML loads 2.5 into an int as 2.
func Load(schema *Schema, data []byte) (*Decision, error) {
	file, err := readForCheck(data)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errDecisions, err)
	}

	if err := schema.compiled.Validate(file); err != nil {
		return nil, fmt.Errorf("%w: %w", errDecisions, err)
	}

	var decision Decision
	if err := decode(data, &decision); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: %w", errDecisions, err)
	}

	for _, name := range slices.Sorted(maps.Keys(decision.Events)) {
		if err := decision.Events[name].checkVerses(); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", errDecisions, name, err)
		}
	}

	return &decision, nil
}

// readForCheck reads the verse numbers under links as text, since the schema
// checker refuses keys that are numbers.
func readForCheck(data []byte) (map[string]any, error) {
	file := map[string]any{}
	if err := decode(data, &file); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}

	if file["links"] == nil {
		return file, nil
	}

	var verses struct {
		Links map[string]any `yaml:"links"`
	}
	if err := yaml.Unmarshal(data, &verses); err != nil {
		return nil, fmt.Errorf("links: %w", err)
	}

	file["links"] = verses.Links

	return file, nil
}
