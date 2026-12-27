package decision

import (
	"encoding/json"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Link is written "Abram: Abraham".
type Link struct {
	Words string
	Name  string // empty for ~, which leaves the words plain
}

func (l *Link) UnmarshalYAML(node *yaml.Node) error {
	var link map[string]string
	if err := node.Decode(&link); err != nil {
		return fmt.Errorf("link: %w", err)
	}

	// The schema allows only one.
	for words, name := range link {
		*l = Link{Words: words, Name: name}
	}

	return nil
}

// MarshalJSON writes the link as its file does, with null for ~.
func (l Link) MarshalJSON() ([]byte, error) {
	link := map[string]*string{l.Words: &l.Name}
	if l.Name == "" {
		link[l.Words] = nil
	}

	data, _ := json.Marshal(link) // cannot fail

	return data, nil
}
