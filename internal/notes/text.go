package notes

import (
	"strconv"
	"strings"

	"github.com/zerdaks/open-book/internal/model"
)

// readText keeps mistakes as they are, for ChapterText.Validate to find.
func readText(text []byte) model.ChapterText {
	chapter := model.ChapterText{Source: string(text)}

	verses, references, _ := strings.Cut(chapter.Source, "\n## Cross-references\n")

	for line := range strings.Lines(verses) {
		if line = strings.TrimSpace(line); line != "" {
			chapter.Verses = append(chapter.Verses, readVerse(line))
		}
	}

	for line := range strings.Lines(references) {
		chapter.CrossReferences = append(chapter.CrossReferences, readReferences(line)...)
	}

	return chapter
}

// readVerse reads "1 Now the whole world ... ^v1".
func readVerse(line string) model.Verse {
	var verse model.Verse

	first, rest, _ := strings.Cut(line, " ")
	if number, err := strconv.Atoi(first); err == nil {
		verse.Number = number
		line = rest
	}

	if i := strings.LastIndex(line, " ^"); i >= 0 {
		verse.ID = line[i+len(" ^"):]
		line = line[:i]
	}

	verse.Text = line

	parts := strings.Split(line, "[[")
	for i, part := range parts[1:] {
		text, _, _ := strings.Cut(part, "]]")
		link := readLink(text)
		link.Embed = strings.HasSuffix(parts[i], "!")

		verse.Links = append(verse.Links, link)
	}

	return verse
}

// readReferences reads "- Verse 1: [[acts-2#^v6|Acts 2:6]] (24), [[...]] (3)".
func readReferences(line string) []model.CrossReference {
	row, _, _ := strings.Cut(line, ":")
	verse, _ := strconv.Atoi(strings.TrimPrefix(row, "- Verse "))

	parts := strings.Split(line, "[[")
	references := make([]model.CrossReference, 0, len(parts)-1)

	for i, part := range parts[1:] {
		text, after, _ := strings.Cut(part, "]]")
		reference := model.CrossReference{Verse: verse, Link: readLink(text)}
		reference.Link.Embed = strings.HasSuffix(parts[i], "!")

		score, _, _ := strings.Cut(strings.TrimPrefix(after, " ("), ")")
		if number, err := strconv.Atoi(score); err == nil {
			reference.Score = &number
		}

		references = append(references, reference)
	}

	return references
}

// readLink reads "acts-2#^v6|Acts 2:6".
func readLink(link string) model.Link {
	target, text, _ := strings.Cut(link, "|")
	note, verse, _ := strings.Cut(target, "#^")

	return model.Link{Note: note, Verse: verse, Text: text}
}
