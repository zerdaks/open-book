package write

import (
	"encoding/json"
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decisions"
)

// newDocument joins a chapter's brief and the decisions its notes are made from into one
// JSON document, with the same field names as their YAML files.
func newDocument(chapterBrief brief.Brief, inChapter *decisions.Decisions) ([]byte, error) {
	saved, err := brief.Save(chapterBrief)
	if err != nil {
		return nil, err
	}

	// The saved brief has the YAML names, under "brief".
	document := map[string]any{}
	if err = yaml.Unmarshal(saved, &document); err != nil {
		return nil, fmt.Errorf("brief: %w", err)
	}

	document["decisions"] = inChapter

	data, err := json.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("document: %w", err)
	}

	return data, nil
}
