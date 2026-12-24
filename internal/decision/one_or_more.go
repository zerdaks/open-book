package decision

import (
	"fmt"

	"go.yaml.in/yaml/v3"
)

// OneOrMore is written as one value or a list.
type OneOrMore []string

func (o *OneOrMore) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		*o = OneOrMore{node.Value}

		return nil
	}

	var values []string
	if err := node.Decode(&values); err != nil {
		return fmt.Errorf("one or more: %w", err)
	}

	*o = values

	return nil
}
