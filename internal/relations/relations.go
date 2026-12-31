// Package relations loads what the notes don't say themselves, such as a person's children.
package relations

import (
	"encoding/json"
	"fmt"

	"github.com/zerdaks/open-book/internal/model"
)

type Relations struct {
	Notes   map[string]Note             `json:"notes"`   // by file name, such as "abraham"
	Events  []model.Link                `json:"events"`  // every event, in order
	Periods []model.Link                `json:"periods"` // every period, in order
	Verses  map[string]map[string]Verse `json:"verses"`  // by chapter and verse, such as "genesis-11" and "v10"
}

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
	Mentions   []model.Link `json:"mentions"` // the verses that name it
}

// Verse holds what stands beside a verse.
type Verse struct {
	Events  []model.Link `json:"events"`
	Periods []model.Link `json:"periods"`
	Claims  []model.Link `json:"claims"`
}

func Load(file []byte) (Relations, error) {
	var relations Relations
	if err := json.Unmarshal(file, &relations); err != nil {
		return Relations{}, fmt.Errorf("loading relations: %w", err)
	}

	return relations, nil
}
