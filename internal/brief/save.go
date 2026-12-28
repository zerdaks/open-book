package brief

import (
	"bytes"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Save returns the brief as a YAML file.
func Save(brief Brief) ([]byte, error) {
	return encode(map[string]Brief{"brief": brief})
}

// SaveSourceIDs returns the IDs as a YAML file.
func SaveSourceIDs(ids SourceIDs) ([]byte, error) {
	return encode(ids)
}

func encode(content any) ([]byte, error) {
	var file bytes.Buffer

	encoder := yaml.NewEncoder(&file)
	encoder.SetIndent(2)

	if err := encoder.Encode(content); err != nil {
		return nil, fmt.Errorf("encoding: %w", err)
	}

	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("encoding: %w", err)
	}

	return file.Bytes(), nil
}
