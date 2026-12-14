package site

import (
	"strings"
	"unicode/utf8"

	"github.com/zerdaks/open-book/internal/vault"
)

// descriptionLength is the most characters a description has, about what
// search engines show.
const descriptionLength = 155

// chapterDescription describes a chapter by its title and opening words.
func chapterDescription(c vault.Note) string {
	texts := make([]string, len(c.Verses))
	for i, v := range c.Verses {
		texts[i] = plainText(vault.WithoutHighlights(v.Text))
	}

	return shorten(strings.TrimSpace(title(c)+": "+strings.Join(texts, " ")), descriptionLength)
}

// plainText returns a verse's text with each link replaced by its display text.
func plainText(text string) string {
	return wikilink.ReplaceAllStringFunc(text, func(link string) string {
		m := wikilink.FindStringSubmatch(link)
		if m[3] != "" {
			return m[3]
		}

		return m[1]
	})
}

// shorten returns text on one line, cut after a whole word and ended with "…"
// if it is longer than limit characters.
func shorten(text string, limit int) string {
	words := strings.Fields(text)

	whole := strings.Join(words, " ")
	if utf8.RuneCountInString(whole) <= limit {
		return whole
	}

	short := ""

	for _, word := range words {
		next := strings.TrimSpace(short + " " + word)
		if utf8.RuneCountInString(next) >= limit {
			break
		}

		short = next
	}

	return strings.TrimRight(short, ",;:.—") + "…"
}
