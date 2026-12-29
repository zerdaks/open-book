package write

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/highlights"
	"github.com/zerdaks/open-book/internal/model"
)

// newChapter returns the chapter's own note by file name, such as "genesis-11".
func newChapter(
	document []byte,
	chapterMapping map[string][]string,
	verses []brief.Verse,
	highlighted []highlights.Verse,
	links map[int][]decision.Link,
	chapter bible.Chapter,
) (map[string]model.Chapter, error) {
	fields, err := mapFields(document, nil, chapterMapping)
	if err != nil {
		return nil, err
	}

	// The note has only YAML names, and JSON is YAML too.
	var note model.Chapter
	if err = yaml.Unmarshal(fields, &note); err != nil {
		return nil, fmt.Errorf("front matter: %w", err)
	}

	if note.Text.Verses, err = newVerses(verses, highlighted, links); err != nil {
		return nil, err
	}

	if note.Text.CrossReferences, err = newCrossReferences(verses); err != nil {
		return nil, err
	}

	return map[string]model.Chapter{chapter.String(): note}, nil
}

func newVerses(
	inBrief []brief.Verse,
	highlighted []highlights.Verse,
	links map[int][]decision.Link,
) ([]model.Verse, error) {
	texts := make(map[string]string, len(inBrief))
	for _, verse := range inBrief {
		texts[verse.Number] = verse.Text
	}

	for _, verse := range highlighted {
		number := strconv.Itoa(verse.Verse)

		marked, err := verse.Mark(texts[number]) // there is no text if the chapter lacks the verse
		if err != nil {
			return nil, fmt.Errorf("verse %s: %w", number, err)
		}

		texts[number] = marked
	}

	verses := make([]model.Verse, 0, len(inBrief))

	for _, verse := range inBrief {
		number, err := strconv.Atoi(verse.Number)
		if err != nil {
			return nil, fmt.Errorf("verse number: %w", err)
		}

		text, linked, err := addLinks(texts[verse.Number], links[number])
		if err != nil {
			return nil, fmt.Errorf("verse %d: %w", number, err)
		}

		verses = append(verses, model.Verse{Number: verse.Number, ID: "v" + verse.Number, Text: text, Links: linked})
	}

	return verses, nil
}

// addLinks returns the text with its links, and the links. It looks for each link's words after
// the last link's, so the second "Terah" in a verse can have its own link.
func addLinks(text string, links []decision.Link) (string, []model.Link, error) {
	var (
		done   strings.Builder
		linked []model.Link
	)

	rest := text

	for _, link := range links {
		// The rule in verse_words.rego finds whole words the same way.
		found := regexp.MustCompile(`\b` + regexp.QuoteMeta(link.Words) + `\b`).FindStringIndex(rest)
		if found == nil {
			return "", nil, fmt.Errorf("words not found: %q", link.Words)
		}

		shown := link.Words

		if link.Name != "" { // it is empty for ~
			added := model.Link{Note: newFileName(link.Name), Text: link.Words}
			written, _ := added.MarshalText() // cannot fail
			shown = string(written)

			linked = append(linked, added)
		}

		done.WriteString(rest[:found[0]] + shown)

		rest = rest[found[1]:]
	}

	return done.String() + rest, linked, nil
}

// newCrossReferences returns every verse's related verses, in the brief's order.
func newCrossReferences(inBrief []brief.Verse) ([]model.CrossReference, error) {
	var references []model.CrossReference

	for _, verse := range inBrief {
		for _, related := range verse.RelatedVerses {
			reference := model.CrossReference{Verse: verse.Number, Score: new(related.Score)}
			if err := reference.Link.UnmarshalText([]byte(related.Link)); err != nil {
				return nil, fmt.Errorf("verse %s: %w", verse.Number, err)
			}

			references = append(references, reference)
		}
	}

	return references, nil
}
