package notes

import (
	"fmt"
	"slices"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/model"
)

// Mentions returns a link to each verse that names a note, in Bible order.
func (n *Notes) Mentions(note string) []model.Link {
	var mentions []model.Link

	for _, book := range bible.Books {
		for number := 1; number <= book.Chapters; number++ {
			name := bible.Chapter{Book: book, Number: number}.String()
			chapter := n.Chapters[name]

			for _, verse := range chapter.Text.Verses {
				if slices.ContainsFunc(verse.Links, func(link model.Link) bool { return link.Note == note }) {
					text := fmt.Sprintf("%s:%d", chapter.Aliases.Name(), verse.Number)
					mentions = append(mentions, model.Link{Note: name, Verse: verse.ID, Text: text})
				}
			}
		}
	}

	return mentions
}
