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
	Children   []model.Link `json:"children"`
	Siblings   []model.Link `json:"siblings"`
	Ancestors  []model.Link `json:"ancestors"`
	BornHere   []model.Link `json:"born_here"`
	DiedHere   []model.Link `json:"died_here"`
	Places     []model.Link `json:"places"`
	Borders    []model.Link `json:"borders"`
	Members    []model.Link `json:"members"`
	Subgroups  []model.Link `json:"subgroups"`
	Events     []model.Link `json:"events"`
	Periods    []model.Link `json:"periods"`
	Parts      []model.Link `json:"parts"`
	FollowedBy []model.Link `json:"followed_by"`
}

func Load(file []byte) (Relations, error) {
	var relations Relations
	if err := json.Unmarshal(file, &relations); err != nil {
		return nil, fmt.Errorf("loading relations: %w", err)
	}

	return relations, nil
}
