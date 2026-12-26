package pages

import (
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// Mention is a verse that names the page's person, place or group.
type Mention struct {
	Verse Link          `json:"verse"`
	Text  []MentionPart `json:"text"`
}

// MentionPart is a piece of the verse's text.
type MentionPart struct {
	Text  string `json:"text"`
	Named bool   `json:"named,omitempty"` // names the page's person, place or group
}

// newMentions takes the name of the page's file, such as "abraham".
func newMentions(all *notes.Notes, file string) []Mention {
	found := all.Mentions(file)
	mentions := make([]Mention, 0, len(found)) // not nil

	for _, mention := range found {
		parts := model.Verse{Text: mention.Verse.Plain()}.Parts() // a mention shows no highlights
		text := make([]MentionPart, 0, len(parts))

		for _, part := range parts {
			named := part.Link != nil && part.Link.Note == file
			text = append(text, MentionPart{Text: part.Text, Named: named})
		}

		mentions = append(mentions, Mention{linkToVerse(all, mention.Link), text})
	}

	return mentions
}
