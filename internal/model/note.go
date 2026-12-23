package model

import (
	"errors"
	"fmt"
	"io"
)

var errNote = errors.New("front matter")

// LoadNote checks the schema first, since YAML loads 2.5 into an int as 2.
func LoadNote[T any](schema Schema, frontMatter []byte) (*T, error) {
	var properties any = map[string]any{}
	if err := decode(frontMatter, &properties); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: %w", errNote, err)
	}

	if err := schema.compiled.Validate(properties); err != nil {
		return nil, fmt.Errorf("%w: %w", errNote, err)
	}

	var note T
	if err := decode(frontMatter, &note); err != nil {
		return nil, fmt.Errorf("%w: %w", errNote, err)
	}

	if err := validate.Struct(note); err != nil {
		return nil, fmt.Errorf("%w: %w", errNote, err)
	}

	return &note, nil
}
