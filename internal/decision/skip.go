package decision

import (
	"encoding/json"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Skip is written "everywhere" or as a list of verses.
type Skip struct {
	Everywhere bool
	Verses     []int
}

func (s *Skip) UnmarshalYAML(node *yaml.Node) error {
	// The schema allows no other text.
	if node.Kind == yaml.ScalarNode {
		*s = Skip{Everywhere: true}

		return nil
	}

	var verses []int
	if err := node.Decode(&verses); err != nil {
		return fmt.Errorf("skip: %w", err)
	}

	*s = Skip{Verses: verses}

	return nil
}

// MarshalJSON writes the skip as its file does.
func (s Skip) MarshalJSON() ([]byte, error) {
	if s.Everywhere {
		return []byte(`"everywhere"`), nil
	}

	data, _ := json.Marshal(s.Verses) // cannot fail

	return data, nil
}
