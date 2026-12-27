package write

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/model"
)

var errNoField = errors.New("the note has no such field")

// Maps holds the paths to each field of a note.
type Maps struct {
	Group  map[string][]string
	Event  map[string][]string
	Period map[string][]string
}

func LoadMaps(folder fs.FS) (Maps, error) {
	group, err := loadMap(folder, "group.yaml", new(model.Group))
	if err != nil {
		return Maps{}, err
	}

	event, err := loadMap(folder, "event.yaml", new(model.Event))
	if err != nil {
		return Maps{}, err
	}

	period, err := loadMap(folder, "period.yaml", new(model.Period))
	if err != nil {
		return Maps{}, err
	}

	return Maps{Group: group, Event: event, Period: period}, nil
}

// loadMap refuses a field that the note does not have.
func loadMap(folder fs.FS, file string, note any) (map[string][]string, error) {
	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return nil, fmt.Errorf("reading map: %w", err)
	}

	var paths map[string][]string
	if err := yaml.Unmarshal(data, &paths); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	if err := checkFields(paths, note); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	return paths, nil
}

func checkFields(paths map[string][]string, note any) error {
	for field := range paths {
		data, err := yaml.Marshal(map[string]any{field: nil}) // nil fits a field of any type
		if err != nil {
			return fmt.Errorf("%s: %w", field, err)
		}

		decoder := yaml.NewDecoder(bytes.NewReader(data))
		decoder.KnownFields(true)

		if err := decoder.Decode(note); err != nil {
			return fmt.Errorf("%w: %q", errNoField, field)
		}
	}

	return nil
}
