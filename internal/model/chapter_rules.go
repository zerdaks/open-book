package model

import (
	"errors"
	"fmt"
	"strings"
)

var (
	errNoVerses       = errors.New("no verses")
	errVerseNumber    = errors.New("verses are not numbered in order")
	errVerseID        = errors.New("verse does not end with its own ID")
	errHighlight      = errors.New("highlight is not closed")
	errHighlightWord  = errors.New("highlight does not start and end with a word")
	errHighlightLink  = errors.New("highlight is inside a link")
	errLinkText       = errors.New("link has no display text")
	errEmbed          = errors.New("embed instead of a link")
	errMarkdownLink   = errors.New("link is not written as [[...]]")
	errHeadingLink    = errors.New("link to a heading")
	errReferenceVerse = errors.New("cross-reference does not name its verse")
	errReferenceScore = errors.New("cross-reference has no score")
	errTag            = errors.New("tag")
)

// Validate returns the first rule that the text breaks.
func (t ChapterText) Validate() error {
	rules := []func() error{
		t.hasVerses,
		t.versesAreInOrder,
		t.versesEndWithTheirID,
		t.highlightsAreClosed,
		t.highlightsStartAndEndWithAWord,
		t.highlightsAreOutsideLinks,
		t.linksHaveText,
		t.linksAreNotEmbeds,
		t.linksAreNotMarkdown,
		t.linksAreNotToHeadings,
		t.crossReferencesNameTheirVerse,
		t.crossReferencesHaveAScore,
		t.hasNoTags,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

func (t ChapterText) hasVerses() error {
	if len(t.Verses) == 0 {
		return errNoVerses
	}

	return nil
}

func (t ChapterText) versesAreInOrder() error {
	for i, verse := range t.Verses {
		if verse.Number != i+1 {
			return fmt.Errorf("%w: verse %d is numbered %d", errVerseNumber, i+1, verse.Number)
		}
	}

	return nil
}

func (t ChapterText) versesEndWithTheirID() error {
	for _, verse := range t.Verses {
		if verse.ID != fmt.Sprintf("v%d", verse.Number) {
			return fmt.Errorf("%w: verse %d has the ID %q", errVerseID, verse.Number, verse.ID)
		}
	}

	return nil
}

func (t ChapterText) highlightsAreClosed() error {
	for _, verse := range t.Verses {
		if strings.Count(verse.Text, "==")%2 != 0 {
			return fmt.Errorf("%w: verse %d", errHighlight, verse.Number)
		}
	}

	return nil
}

func (t ChapterText) highlightsStartAndEndWithAWord() error {
	for _, verse := range t.Verses {
		// Every second part is highlighted.
		parts := strings.Split(verse.Text, "==")
		for i := 1; i < len(parts); i += 2 {
			if words := parts[i]; words == "" || words != strings.TrimSpace(words) {
				return fmt.Errorf("%w: verse %d, %q", errHighlightWord, verse.Number, words)
			}
		}
	}

	return nil
}

func (t ChapterText) highlightsAreOutsideLinks() error {
	for _, verse := range t.Verses {
		for _, link := range verse.Links {
			if strings.Contains(link.Note+"#"+link.Verse+"|"+link.Text, "==") {
				return fmt.Errorf("%w: verse %d", errHighlightLink, verse.Number)
			}
		}
	}

	return nil
}

func (t ChapterText) linksHaveText() error {
	for _, link := range t.Links() {
		if link.Text == "" {
			return fmt.Errorf("%w: %q", errLinkText, link.Note)
		}
	}

	return nil
}

func (t ChapterText) linksAreNotEmbeds() error {
	for _, link := range t.Links() {
		if link.Embed {
			return fmt.Errorf("%w: %q", errEmbed, link.Note)
		}
	}

	return nil
}

// linksAreNotMarkdown refuses [text](file). "]]" ends a [[link]], so it is left out.
func (t ChapterText) linksAreNotMarkdown() error {
	before, _, found := strings.Cut(strings.ReplaceAll(t.Source, "]]", ""), "](")
	if found {
		return fmt.Errorf("%w: %q", errMarkdownLink, before[strings.LastIndex(before, "[")+1:])
	}

	return nil
}

func (t ChapterText) linksAreNotToHeadings() error {
	for _, link := range t.Links() {
		if strings.Contains(link.Note, "#") {
			return fmt.Errorf("%w: %q", errHeadingLink, link.Note)
		}
	}

	return nil
}

func (t ChapterText) crossReferencesNameTheirVerse() error {
	for _, reference := range t.CrossReferences {
		if reference.Verse == 0 {
			return fmt.Errorf("%w: %q", errReferenceVerse, reference.Link.Text)
		}
	}

	return nil
}

func (t ChapterText) crossReferencesHaveAScore() error {
	for _, reference := range t.CrossReferences {
		if reference.Score == nil {
			return fmt.Errorf("%w: %q", errReferenceScore, reference.Link.Text)
		}
	}

	return nil
}

func (t ChapterText) hasNoTags() error {
	for word := range strings.FieldsSeq(t.Source) {
		// A heading starts with "#" too, but as a word of its own.
		if strings.HasPrefix(word, "#") && strings.Trim(word, "#") != "" {
			return fmt.Errorf("%w: %q", errTag, word)
		}
	}

	return nil
}

// Links returns the links of the verses and the cross-references.
func (t ChapterText) Links() []Link {
	var links []Link

	for _, verse := range t.Verses {
		links = append(links, verse.Links...)
	}

	for _, reference := range t.CrossReferences {
		links = append(links, reference.Link)
	}

	return links
}
