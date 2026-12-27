package model

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"go.yaml.in/yaml/v3"
)

var (
	errNote         = errors.New("front matter")
	errNoProperties = errors.New(`no properties between two "---" lines`)
	errText         = errors.New("text outside a chapter")
)

// LoadNote reads a note's whole file.
func LoadNote[T any](schema Schema, file []byte) (*T, error) {
	properties, text := split(file)
	if properties == nil {
		return nil, errNoProperties
	}

	var note T

	chapter, isChapter := any(&note).(*Chapter)
	if !isChapter && len(bytes.TrimSpace(text)) > 0 {
		return nil, errText
	}

	if err := loadProperties(schema, properties, &note); err != nil {
		return nil, fmt.Errorf("properties: %w", err)
	}

	if isChapter {
		chapter.Text = readText(text)
		if err := chapter.Text.Check(); err != nil {
			return nil, fmt.Errorf("text: %w", err)
		}
	}

	return &note, nil
}

// split separates the properties, between "---" lines, from the text.
func split(file []byte) ([]byte, []byte) {
	file = bytes.ReplaceAll(file, []byte("\r\n"), []byte("\n"))

	if !bytes.HasPrefix(file, []byte("---\n")) {
		return nil, file
	}

	// The last line may have no newline.
	properties, text, closed := bytes.Cut(append(file[len("---"):], '\n'), []byte("\n---\n"))
	if !closed {
		return nil, file
	}

	return properties, text
}

// loadProperties checks the schema first, since YAML loads 2.5 into an int as 2.
func loadProperties(schema Schema, frontMatter []byte, note any) error {
	var properties any = map[string]any{}
	if err := decode(frontMatter, &properties); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: %w", errNote, err)
	}

	if err := schema.compiled.Validate(properties); err != nil {
		return fmt.Errorf("%w: %w", errNote, err)
	}

	if err := decode(frontMatter, note); err != nil {
		return fmt.Errorf("%w: %w", errNote, err)
	}

	if err := validate.Struct(note); err != nil {
		return fmt.Errorf("%w: %w", errNote, err)
	}

	return nil
}

// SaveNote leaves out empty properties, and writes instance_of, chronology and the name
// without its brackets itself.
func SaveNote[T Chapter | Person | Place | Group | Event | Period | Border](note T) ([]byte, error) {
	var properties any = note
	if kind, ok := properties.(interface{ withInstanceOf() any }); ok { // not a chapter
		properties = kind.withInstanceOf()
	}

	if named, ok := properties.(interface{ withShortName() any }); ok { // not a chapter or a border
		properties = named.withShortName()
	}

	if dated, ok := properties.(interface{ withChronology() any }); ok { // a person, event or period
		properties = dated.withChronology()
	}

	var markdown bytes.Buffer

	markdown.WriteString("---\n")

	encoder := yaml.NewEncoder(&markdown)
	encoder.SetIndent(2)

	if err := encoder.Encode(properties); err != nil {
		return nil, fmt.Errorf("%w: %w", errNote, err)
	}

	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("%w: %w", errNote, err)
	}

	markdown.WriteString("---\n")

	if chapter, ok := any(note).(Chapter); ok {
		markdown.WriteString(chapter.Text.write())
	}

	return markdown.Bytes(), nil
}
