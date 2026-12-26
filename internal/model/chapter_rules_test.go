package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// each rule refuses a text that breaks it.
func TestChapterText_Check(t *testing.T) {
	verse := func(text string, links ...Link) ChapterText {
		return ChapterText{Verses: []Verse{{Number: "1", ID: "v1", Text: text, Links: links}}, Source: text}
	}

	reference := func(reference CrossReference) ChapterText {
		text := verse("They settled.")
		text.CrossReferences = []CrossReference{reference}

		return text
	}

	acts := Link{Note: "acts-2", Verse: "v6", Text: "Acts 2:6"}

	tests := map[string]struct {
		text ChapterText
		want error
	}{
		"has verses":                           {ChapterText{}, errNoVerses},
		"verses are in order":                  {ChapterText{Verses: []Verse{{Number: "1", ID: "v1"}, {Number: "3", ID: "v3"}}}, errVerseNumber},
		"verses end with their ID":             {ChapterText{Verses: []Verse{{Number: "1", ID: "v2"}}}, errVerseID},
		"highlights are closed":                {verse("==a city"), errHighlight},
		"highlights start and end with a word": {verse("== a city=="), errHighlightWord},
		"highlights are outside links":         {verse("[[shinar|==Shinar==]]", Link{Note: "shinar", Text: "==Shinar=="}), errHighlightLink},
		"links have text":                      {verse("[[shinar]]", Link{Note: "shinar"}), errLinkText},
		"links are not embeds":                 {verse("![[shinar|Shinar]]", Link{Note: "shinar", Text: "Shinar", Embed: true}), errEmbed},
		"links are not Markdown":               {verse("[Shinar](shinar.md)"), errMarkdownLink},
		"links are not to headings":            {verse("[[shinar#Plain|Shinar]]", Link{Note: "shinar#Plain", Text: "Shinar"}), errHeadingLink},
		"cross-references name their verse":    {reference(CrossReference{Link: acts, Score: new(24)}), errReferenceVerse},
		"cross-references have a score":        {reference(CrossReference{Verse: "1", Link: acts}), errReferenceScore},
		"has no tags":                          {verse("They settled. #shinar"), errTag},
	}

	for rule, test := range tests {
		t.Run(rule, func(t *testing.T) {
			require.ErrorIs(t, test.text.Check(), test.want)
		})
	}
}
