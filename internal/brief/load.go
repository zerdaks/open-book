package brief

import (
	"bytes"
	"fmt"

	"go.yaml.in/yaml/v3"
)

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
