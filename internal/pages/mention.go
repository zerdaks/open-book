package pages

import (
	"fmt"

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
	found := all.Relations.Notes[file].Mentions
	mentions := make([]Mention, 0, len(found)) // not nil

	for _, link := range found {
		chapter := all.Chapters[link.Note]

		for _, verse := range chapter.Text.Verses {
			if verse.ID == link.Verse {
				link.Text = fmt.Sprintf("%s:%s", chapter.Aliases.Name(), verse.Number)
				mentions = append(mentions, Mention{linkToVerse(all, link), mentionText(verse, file)})
			}
		}
	}

	return mentions
}

func mentionText(verse model.Verse, file string) []MentionPart {
	parts := model.Verse{Text: verse.Plain()}.Parts() // a mention shows no highlights
	text := make([]MentionPart, 0, len(parts))

	for _, part := range parts {
		named := part.Link != nil && part.Link.Note == file
		text = append(text, MentionPart{Text: part.Text, Named: named})
	}

	return text
}
