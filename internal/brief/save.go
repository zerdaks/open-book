package brief

import (
	"bytes"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Save returns the brief as a YAML file.
func Save(brief Brief) ([]byte, error) {
	var file bytes.Buffer

	encoder := yaml.NewEncoder(&file)
	encoder.SetIndent(2)

	if err := encoder.Encode(map[string]Brief{"brief": brief}); err != nil {
		return nil, fmt.Errorf("brief: %w", err)
	}

	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("brief: %w", err)
	}

	return file.Bytes(), nil
}
