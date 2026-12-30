package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestSiblings(t *testing.T) {
	siblings := []model.Link{
		{Note: "no-note"}, {Note: "no-date"}, {Note: "born-ad-30"}, {Note: "born-5-bc-too"}, {Note: "born-5-bc"}, {Note: "a-no-note"},
	}
	all := &Notes{People: map[string]model.Person{
		"james":         {Sibling: siblings},
		"no-date":       {},
		"born-ad-30":    {DateOfBirth: 30},
		"born-5-bc":     {DateOfBirth: -5},
		"born-5-bc-too": {DateOfBirth: -5},
	}}

	assert.Equal(t, []model.Link{
		{Note: "born-5-bc"}, {Note: "born-5-bc-too"}, {Note: "born-ad-30"}, {Note: "no-date"}, {Note: "a-no-note"}, {Note: "no-note"},
	}, all.Siblings("james"))
	assert.Equal(t, model.Link{Note: "no-note"}, siblings[0], "the note keeps its own order")
	assert.Empty(t, all.Siblings("no-date"))
}
