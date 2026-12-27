package write

import (
	"encoding/json"
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decisions"
)

// newDocument joins a chapter's brief and every chapter's decisions into one JSON
// document, with the same field names as their YAML files. Links and skips are by chapter,
// then as in the file.
func newDocument(chapterBrief brief.Brief, allDecisions *decisions.Decisions) ([]byte, error) {
	saved, err := brief.Save(chapterBrief)
	if err != nil {
		return nil, err
	}

	// The saved brief has the YAML names, under "brief".
	document := map[string]any{}
	if err = yaml.Unmarshal(saved, &document); err != nil {
		return nil, fmt.Errorf("brief: %w", err)
	}

	document["decisions"] = allDecisions

	data, err := json.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("document: %w", err)
	}

	return data, nil
}
