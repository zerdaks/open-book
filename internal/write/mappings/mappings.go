// Package mappings loads the paths that say where the value of each field in a note comes from.
package mappings

import (
	"fmt"
	"io/fs"

	"go.yaml.in/yaml/v3"
)

// Mappings holds the paths to each field of a note.
type Mappings struct {
	Person  map[string][]string
	Place   map[string][]string
	Group   map[string][]string
	Event   map[string][]string
	Period  map[string][]string
	Chapter map[string][]string
}

func Load(folder fs.FS) (Mappings, error) {
	person, err := loadMapping(folder, "person.yaml")
	if err != nil {
		return Mappings{}, err
	}

	place, err := loadMapping(folder, "place.yaml")
	if err != nil {
		return Mappings{}, err
	}

	group, err := loadMapping(folder, "group.yaml")
	if err != nil {
		return Mappings{}, err
	}

	event, err := loadMapping(folder, "event.yaml")
	if err != nil {
		return Mappings{}, err
	}

	period, err := loadMapping(folder, "period.yaml")
	if err != nil {
		return Mappings{}, err
	}

	chapter, err := loadMapping(folder, "chapter.yaml")
	if err != nil {
		return Mappings{}, err
	}

	return Mappings{Person: person, Place: place, Group: group, Event: event, Period: period, Chapter: chapter}, nil
}

// loadMapping returns the paths to each field, by its name in the note.
func loadMapping(folder fs.FS, file string) (map[string][]string, error) {
	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return nil, fmt.Errorf("reading mapping: %w", err)
	}

	var paths map[string][]string
	if err := yaml.Unmarshal(data, &paths); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	return paths, nil
}
