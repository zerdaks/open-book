package source

import (
	_ "embed" // for inconsistenciesYAML
	"fmt"

	"go.yaml.in/yaml/v3"
)

//go:embed inconsistencies.yaml
var inconsistenciesYAML []byte

// inconsistencies holds the corrections to each source's values.
type inconsistencies struct {
	Verses    map[string]corrections `yaml:"verses"`
	Names     map[string]corrections `yaml:"names"`
	Relations map[string]corrections `yaml:"relations"`
}

// corrections maps a source's values to ours, or to "" to leave them as they are.
type corrections map[string]string

// readInconsistencies reads inconsistencies.yaml.
func readInconsistencies() (inconsistencies, error) {
	var listed inconsistencies
	if err := yaml.Unmarshal(inconsistenciesYAML, &listed); err != nil {
		return inconsistencies{}, fmt.Errorf("inconsistencies.yaml: %w", err)
	}

	return listed, nil
}

// correct returns our value for a source's, or the same one if it has none.
func (c corrections) correct(value string) string {
	if corrected := c[value]; corrected != "" {
		return corrected
	}

	return value
}
