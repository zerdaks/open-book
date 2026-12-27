package write

import (
	"fmt"
	"io/fs"

	"go.yaml.in/yaml/v3"
)

// Maps holds the paths to each field of a note.
type Maps struct {
	Group map[string][]string
}

func LoadMaps(folder fs.FS) (Maps, error) {
	data, err := fs.ReadFile(folder, "group.yaml")
	if err != nil {
		return Maps{}, fmt.Errorf("reading map: %w", err)
	}

	var maps Maps
	if err := yaml.Unmarshal(data, &maps.Group); err != nil {
		return Maps{}, fmt.Errorf("group.yaml: %w", err)
	}

	return maps, nil
}
