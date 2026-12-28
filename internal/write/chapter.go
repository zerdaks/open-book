package write

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/model"
)

// newChapter returns the chapter's own note by file name, such as "genesis-11". It keeps the
// current note's text.
func newChapter(document []byte, chapterMapping map[string][]string, current model.Chapter, chapter bible.Chapter) (map[string]model.Chapter, error) {
	fields, err := mapFields(document, nil, chapterMapping)
	if err != nil {
		return nil, err
	}

	// The note has only YAML names, and JSON is YAML too.
	var note model.Chapter
	if err := yaml.Unmarshal(fields, &note); err != nil {
		return nil, fmt.Errorf("front matter: %w", err)
	}

	note.Text = current.Text

	return map[string]model.Chapter{chapter.String(): note}, nil
}
