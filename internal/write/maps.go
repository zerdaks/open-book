package write

import (
	"fmt"
	"io/fs"

	"go.yaml.in/yaml/v3"
)

// Maps holds the paths to each field of a note.
type Maps struct {
	Group  map[string][]string
	Event  map[string][]string
	Period map[string][]string
}

func LoadMaps(folder fs.FS) (Maps, error) {
	group, err := loadMap(folder, "group.yaml")
	if err != nil {
		return Maps{}, err
	}

	event, err := loadMap(folder, "event.yaml")
	if err != nil {
		return Maps{}, err
	}

	period, err := loadMap(folder, "period.yaml")
	if err != nil {
		return Maps{}, err
	}

	return Maps{Group: group, Event: event, Period: period}, nil
}

// loadMap returns the paths to each field, by its name in the note.
func loadMap(folder fs.FS, file string) (map[string][]string, error) {
	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return nil, fmt.Errorf("reading map: %w", err)
	}

	var paths map[string][]string
	if err := yaml.Unmarshal(data, &paths); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	return paths, nil
}
