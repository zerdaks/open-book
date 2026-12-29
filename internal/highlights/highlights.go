// Package highlights loads the text to highlight in each verse, and holds the schema of their
// file.
package highlights

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/bible"
)

const (
	file       = "highlights.yaml"
	schemaFile = "highlights.schema.yaml"
)

//go:embed highlights.schema.yaml
var schemaData []byte

var errSchema = errors.New("highlights schema")

type Highlights []Chapter

type Chapter struct {
	Chapter string  `yaml:"chapter"` // "genesis-11"
	Verses  []Verse `validate:"unique=Verse" yaml:"verses"`
}

type Verse struct {
	Verse      int      `yaml:"verse"`
	Highlights []string `yaml:"highlights"`
}

// In returns the chapter's verses that have highlights.
func (h Highlights) In(chapter bible.Chapter) []Verse {
	for _, highlighted := range h {
		if highlighted.Chapter == chapter.String() {
			return highlighted.Verses
		}
	}

	return nil
}

// Mark returns the verse's text with "==" around each highlight, everywhere it appears.
func (v Verse) Mark(text string) (string, error) {
	for _, highlight := range v.Highlights {
		if !strings.Contains(text, highlight) {
			return "", fmt.Errorf("highlight not found: %q", highlight)
		}

		text = strings.ReplaceAll(text, highlight, "=="+highlight+"==")
	}

	return text, nil
}

// Load reads highlights.yaml in the folder. It checks the schema first, since YAML loads 2.5
// into an int as 2.
func Load(folder fs.FS) (Highlights, error) {
	schema, err := loadSchema()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errSchema, err)
	}

	data, err := fs.ReadFile(folder, file)
	if err != nil {
		return nil, fmt.Errorf("reading highlights: %w", err)
	}

	var content any
	if err := yaml.Unmarshal(data, &content); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	if err := schema.Validate(content); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	var all Highlights
	if err := yaml.Unmarshal(data, &all); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	// A schema cannot find a chapter or verse that is listed twice.
	if err := validator.New().Var(all, "unique=Chapter,dive"); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	for _, highlighted := range all {
		if _, err := bible.ParseChapter(highlighted.Chapter); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}

	return all, nil
}

func loadSchema() (*jsonschema.Schema, error) {
	var content any
	if err := yaml.Unmarshal(schemaData, &content); err != nil {
		return nil, fmt.Errorf("decoding: %w", err)
	}

	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(schemaFile, content); err != nil {
		return nil, fmt.Errorf("adding: %w", err)
	}

	compiled, err := compiler.Compile(schemaFile)
	if err != nil {
		return nil, fmt.Errorf("compiling: %w", err)
	}

	return compiled, nil
}
