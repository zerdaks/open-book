// Package relations loads what the notes don't say themselves, such as a person's children.
package relations

import (
	"encoding/json"
	"fmt"

	"github.com/zerdaks/open-book/internal/model"
)

// Relations holds each note's relations, by file name, such as "abraham".
type Relations map[string]Note

type Note struct {
	Children []model.Link `json:"children"`
}

func Load(file []byte) (Relations, error) {
	var relations Relations
	if err := json.Unmarshal(file, &relations); err != nil {
		return nil, fmt.Errorf("loading relations: %w", err)
	}

	return relations, nil
}
