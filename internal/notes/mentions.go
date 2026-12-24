package notes

import (
	"fmt"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/model"
)

// Mention is a verse that names a note.
type Mention struct {
	Link  model.Link // to the verse, such as "Genesis 11:24"
	Verse model.Verse
}

// Mentions returns each verse that names a note, in Bible order.
func (n *Notes) Mentions(note string) []Mention {
	var mentions []Mention

	for _, book := range bible.Books {
		for number := 1; number <= book.Chapters; number++ {
			name := bible.Chapter{Book: book, Number: number}.String()
			chapter := n.Chapters[name]

			for _, verse := range chapter.Text.Verses {
				for _, link := range verse.Links {
					if link.Note == note {
						text := fmt.Sprintf("%s:%d", chapter.Aliases.Name(), verse.Number)
						mentions = append(mentions, Mention{model.Link{Note: name, Verse: verse.ID, Text: text}, verse})

						break // a verse that names the note twice is listed once
					}
				}
			}
		}
	}

	return mentions
}
