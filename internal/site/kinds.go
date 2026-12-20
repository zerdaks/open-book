package site

import (
	_ "embed" // for kindsYAML
	"errors"
	"fmt"
	"slices"

	"go.yaml.in/yaml/v3"
)

//go:embed kinds.yaml
var kindsYAML []byte

// otherKind is the kind of a place whose types no kind lists.
const otherKind = "other"

// placeKind is one kind a map draws places as, and the place types it groups.
type placeKind struct {
	name  string
	types []string
}

// errKinds marks a kinds.yaml that cannot be read.
var errKinds = errors.New("kinds.yaml")

// loadKinds reads the kinds, in the file's order.
func loadKinds(data []byte) ([]placeKind, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%w: %w", errKinds, err)
	}

	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w: want a map of kinds to place types", errKinds)
	}

	var kinds []placeKind

	pairs := doc.Content[0].Content
	for i := 0; i+1 < len(pairs); i += 2 {
		k := placeKind{name: pairs[i].Value}
		if err := pairs[i+1].Decode(&k.types); err != nil {
			return nil, fmt.Errorf("%w: %s: %w", errKinds, k.name, err)
		}

		kinds = append(kinds, k)
	}

	return kinds, nil
}

// kindOf returns the kind a map draws a place with these types as: the first
// kind that lists one of them, else "other".
func kindOf(kinds []placeKind, types []string) string {
	for _, k := range kinds {
		for _, t := range types {
			if slices.Contains(k.types, t) {
				return k.name
			}
		}
	}

	return otherKind
}
