package pages

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// descriptionLength is about how many characters search engines show.
const descriptionLength = 155

// ChapterPage is what a chapter's page shows.
type ChapterPage struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`        // its name and opening words
	Previous    *Link       `json:"previous,omitempty"` // empty for Genesis 1
	Next        *Link       `json:"next,omitempty"`     // empty for Revelation 22
	Verses      []VerseText `json:"verses"`
}

type VerseText struct {
	Number int         `json:"number"`
	Text   []VersePart `json:"text"` // empty if the translation leaves the verse out
}

// VersePart is a piece of the verse's text.
type VersePart struct {
	Text        string `json:"text"`
	Href        string `json:"href,omitempty"` // empty if it is not a link, or has no note yet
	Highlighted bool   `json:"highlighted,omitempty"`
}

// NewChapter takes the name of a chapter's file, such as "genesis-11", which
// must be in all.Chapters.
func NewChapter(all *notes.Notes, file string) ChapterPage {
	chapter := all.Chapters[file]

	page := ChapterPage{
		Name:        chapter.Aliases.Name(),
		Description: chapterDescription(chapter),
		Verses:      make([]VerseText, 0, len(chapter.Text.Verses)), // not nil
	}

	for _, verse := range chapter.Text.Verses {
		page.Verses = append(page.Verses, VerseText{verse.Number, verseParts(all, verse)})
	}

	for i, other := range bible.Chapters {
		if other.String() != file {
			continue
		}

		if i > 0 {
			page.Previous = linkToChapter(all, bible.Chapters[i-1])
		}

		if i < len(bible.Chapters)-1 {
			page.Next = linkToChapter(all, bible.Chapters[i+1])
		}
	}

	return page
}

func verseParts(all *notes.Notes, verse model.Verse) []VersePart {
	made := []VersePart{} // not nil

	// Every second piece is highlighted.
	for i, piece := range strings.Split(verse.Text, "==") {
		highlighted := i%2 == 1

		for _, part := range (model.Verse{Text: piece}).Parts() {
			made = append(made, VersePart{Text: part.Text, Href: partHref(all, part), Highlighted: highlighted})
		}
	}

	return made
}

// partHref returns "" if the part is not a link, or has no note yet.
func partHref(all *notes.Notes, part model.Part) string {
	if part.Link == nil {
		return ""
	}

	for _, to := range []linkTo{linkToPerson, linkToPlace, linkToGroup, linkToEvent, linkToPeriod, linkToVerse} {
		if link := to(all, *part.Link); link.Href != "" {
			return link.Href
		}
	}

	return ""
}

// linkToChapter has no address if the chapter has no note yet.
func linkToChapter(all *notes.Notes, chapter bible.Chapter) *Link {
	link := Link{Name: fmt.Sprintf("%s %d", chapter.Book.Name, chapter.Number)}

	if _, ok := all.Chapters[chapter.String()]; ok {
		link.Href = chapterHref(chapter.String())
	}

	return &link
}

func chapterDescription(chapter model.Chapter) string {
	var text strings.Builder

	text.WriteString(chapter.Aliases.Name() + ":")

	for _, verse := range chapter.Text.Verses {
		text.WriteString(" ")

		for _, part := range verse.Parts() {
			text.WriteString(part.Text)
		}
	}

	return shorten(text.String(), descriptionLength)
}

// shorten cuts text after a whole word, and ends it with "…", if it is longer
// than limit characters.
func shorten(text string, limit int) string {
	words := strings.Fields(text)

	whole := strings.Join(words, " ")
	if utf8.RuneCountInString(whole) <= limit {
		return whole
	}

	short := ""

	for _, word := range words {
		next := strings.TrimSpace(short + " " + word)
		if utf8.RuneCountInString(next) >= limit { // leaves room for "…"
			break
		}

		short = next
	}

	return strings.TrimRight(short, ",;:.—") + "…"
}
