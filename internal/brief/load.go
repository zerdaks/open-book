package brief

import (
	"bytes"
	"fmt"
	"io/fs"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/bible"
)

// LoadChapter loads the chapter's brief, such as genesis-12.yaml.
func LoadChapter(folder fs.FS, chapter bible.Chapter) (Brief, error) {
	file := chapter.String() + ".yaml"

	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return Brief{}, fmt.Errorf("reading brief: %w", err)
	}

	loaded, err := Load(data)
	if err != nil {
		return Brief{}, fmt.Errorf("%s: %w", file, err)
	}

	return loaded, nil
}

// Load reads what Save wrote. The fields that Save leaves out are empty.
func Load(data []byte) (Brief, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	var file struct {
		Brief Brief `yaml:"brief"`
	}
	if err := decoder.Decode(&file); err != nil {
		return Brief{}, fmt.Errorf("decoding: %w", err)
	}

	return file.Brief, nil
}
