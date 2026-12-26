package model

import (
	"fmt"
	"strconv"
	"strings"
)

const crossReferencesHeading = "\n## Cross-references\n"

// readText keeps mistakes as they are, for ChapterText.Check to find.
func readText(text []byte) ChapterText {
	chapter := ChapterText{Source: string(text)}

	verses, references, _ := strings.Cut(chapter.Source, crossReferencesHeading)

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
func readVerse(line string) Verse {
	var verse Verse

	first, rest, _ := strings.Cut(line, " ")
	if _, err := strconv.Atoi(first); err == nil {
		verse.Number = first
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
func readReferences(line string) []CrossReference {
	row, _, _ := strings.Cut(line, ":")

	verse := strings.TrimPrefix(row, "- Verse ")
	if number, _ := strconv.Atoi(verse); number == 0 {
		verse = "" // not a verse number
	}

	parts := strings.Split(line, "[[")
	references := make([]CrossReference, 0, len(parts)-1)

	for i, part := range parts[1:] {
		text, after, _ := strings.Cut(part, "]]")
		reference := CrossReference{Verse: verse, Link: readLink(text)}
		reference.Link.Embed = strings.HasSuffix(parts[i], "!")

		score, _, _ := strings.Cut(strings.TrimPrefix(after, " ("), ")")
		if number, err := strconv.Atoi(score); err == nil {
			reference.Score = &number
		}

		references = append(references, reference)
	}

	return references
}

// readLink reads "acts-2#^v6|Acts 2:6". It cannot fail, since it adds the brackets.
func readLink(text string) Link {
	var link Link

	_ = link.UnmarshalText([]byte("[[" + text + "]]"))

	return link
}

// write does not use Source, which a new chapter does not have.
func (t ChapterText) write() string {
	var text strings.Builder

	for _, verse := range t.Verses {
		fmt.Fprintf(&text, "\n%s %s ^%s\n", verse.Number, verse.Text, verse.ID)
	}

	if len(t.CrossReferences) == 0 {
		return text.String()
	}

	text.WriteString(crossReferencesHeading)

	verse := ""

	for _, reference := range t.CrossReferences {
		if reference.Verse == verse {
			text.WriteString(", ")
		} else {
			text.WriteString("\n- Verse " + reference.Verse + ": ")
		}

		text.WriteString(reference.write())

		verse = reference.Verse
	}

	return text.String() + "\n"
}

// write returns "[[acts-2#^v6|Acts 2:6]] (24)".
func (r CrossReference) write() string {
	link, _ := r.Link.MarshalText() // cannot fail
	if r.Score == nil {
		return string(link)
	}

	return fmt.Sprintf("%s (%d)", link, *r.Score)
}
