package notes

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
)

func TestReadLink(t *testing.T) {
	tests := map[string]model.Link{
		"acts-2#^v6|Acts 2:6": {Note: "acts-2", Verse: "v6", Text: "Acts 2:6"},
		"shinar|Shinar":       {Note: "shinar", Text: "Shinar"},
		"shinar":              {Note: "shinar"},
		"shinar#Plain|Shinar": {Note: "shinar#Plain", Text: "Shinar"},
	}

	for link, want := range tests {
		assert.Equal(t, want, readLink(link), link)
	}
}

func TestReadVerse(t *testing.T) {
	tests := map[string]model.Verse{
		"1 They settled. ^v1": {Number: 1, ID: "v1", Text: "They settled."},
		"They settled. ^v1":   {ID: "v1", Text: "They settled."},
		"1 They settled.":     {Number: 1, Text: "They settled."},
		"1 [[a|A]] and [[b|B]] ^v1": {
			Number: 1, ID: "v1", Text: "[[a|A]] and [[b|B]]",
			Links: []model.Link{{Note: "a", Text: "A"}, {Note: "b", Text: "B"}},
		},
		"1 ![[a|A]] ^v1": {
			Number: 1, ID: "v1", Text: "![[a|A]]",
			Links: []model.Link{{Note: "a", Text: "A", Embed: true}},
		},
	}

	for line, want := range tests {
		assert.Equal(t, want, readVerse(line), line)
	}
}

func TestReadReferences(t *testing.T) {
	a, b := model.Link{Note: "a", Text: "A"}, model.Link{Note: "b", Text: "B"}

	tests := map[string][]model.CrossReference{
		"- Verse 1: [[a|A]] (24)":              {{Verse: 1, Link: a, Score: new(24)}},
		"- Verse 1: [[a|A]] (0), [[b|B]] (-2)": {{Verse: 1, Link: a, Score: new(0)}, {Verse: 1, Link: b, Score: new(-2)}},
		"- Verse 1: [[a|A]]":                   {{Verse: 1, Link: a}},
		"- Verse 1: ![[a|A]] (24)":             {{Verse: 1, Link: model.Link{Note: "a", Text: "A", Embed: true}, Score: new(24)}},
		"- [[a|A]] (24)":                       {{Link: a, Score: new(24)}},
	}

	for line, want := range tests {
		assert.Equal(t, want, readReferences(line), line)
	}
}

func TestReadText(t *testing.T) {
	text := readText([]byte("\n1 One. ^v1\n\n2 Two. ^v2\n\n## Cross-references\n\n- Verse 1: [[a|A]] (24)\n- Verse 2: [[b|B]] (3)\n"))

	assert.Len(t, text.Verses, 2)
	assert.Len(t, text.CrossReferences, 2)
}
