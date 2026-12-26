package model

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"go.yaml.in/yaml/v3"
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

// SaveNote returns the note as Markdown, without its empty properties.
func SaveNote[T Person | Place | Group | Event | Period | Border](note T) ([]byte, error) {
	var markdown bytes.Buffer

	markdown.WriteString("---\n")

	encoder := yaml.NewEncoder(&markdown)
	encoder.SetIndent(2)

	if err := encoder.Encode(note); err != nil {
		return nil, fmt.Errorf("%w: %w", errNote, err)
	}

	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("%w: %w", errNote, err)
	}

	markdown.WriteString("---\n")

	return markdown.Bytes(), nil
}
