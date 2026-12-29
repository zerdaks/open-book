package write

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/brief"
	"github.com/zerdaks/open-book/internal/decision"
	"github.com/zerdaks/open-book/internal/decisions"
	"github.com/zerdaks/open-book/internal/highlights"
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/write/mappings"
)

func TestNewChapter(t *testing.T) {
	chapter, err := bible.ParseChapter("genesis-11")
	require.NoError(t, err)

	verses := []brief.Verse{
		{Number: "1", Text: "Now the whole world had one language", Events: []string{"recBabel"}},
		{Number: "2", Text: "they found a plain in the land of Shinar"},
	}
	links := map[int][]decision.Link{2: {{Words: "Shinar", Name: "Shinar"}}}

	chapters, err := newChapter(
		[]byte(`{"names": ["Genesis 11"]}`),
		map[string][]string{"aliases": {"names"}},
		verses, nil, links, chapter,
	)
	require.NoError(t, err)
	assert.Equal(t, map[string]model.Chapter{
		"genesis-11": {Aliases: model.Aliases{"Genesis 11"}, Text: model.ChapterText{Verses: []model.Verse{
			{Number: "1", ID: "v1", Text: "Now the whole world had one language"},
			{
				Number: "2", ID: "v2", Text: "they found a plain in the land of [[shinar|Shinar]]",
				Links: []model.Link{{Note: "shinar", Text: "Shinar"}},
			},
		}}},
	}, chapters)
}

func TestNewVerses_WordsNotFound(t *testing.T) {
	verses := []brief.Verse{{Number: "28", Text: "During his father Terah’s lifetime, Haran died"}}
	terah := decision.Link{Words: "Terah", Name: "Terah (son of Nahor)"}
	haran := decision.Link{Words: "Haran", Name: "Haran (son of Terah)"}

	tests := map[string]struct {
		links []decision.Link
		want  string
	}{
		"not in the verse":      {[]decision.Link{{Words: "Lot", Name: "Lot"}}, `verse 28: words not found: "Lot"`},
		"only in a longer word": {[]decision.Link{{Words: "Har", Name: "Haran (city)"}}, `verse 28: words not found: "Har"`},
		"before the last link":  {[]decision.Link{haran, terah}, `verse 28: words not found: "Terah"`},
		"fewer than the links":  {[]decision.Link{terah, terah}, `verse 28: words not found: "Terah"`},
		"left plain":            {[]decision.Link{{Words: "Lot"}}, `verse 28: words not found: "Lot"`},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := newVerses(verses, nil, map[int][]decision.Link{28: test.links})
			require.EqualError(t, err, test.want)
		})
	}
}

func TestNewVerses_Highlights(t *testing.T) {
	verses := []brief.Verse{{Number: "28", Text: "Haran died in his native land, in Ur of the Chaldeans"}}
	links := map[int][]decision.Link{28: {
		{Words: "Haran", Name: "Haran (son of Terah)"},
		{Words: "Ur of the Chaldeans", Name: "Ur (city)"},
	}}

	tests := map[string]struct {
		highlighted   highlights.Verse
		want, wantErr string
	}{
		"around a link": {
			highlighted: highlights.Verse{Verse: 28, Highlights: []string{"Haran died"}},
			want:        "==[[haran-son-of-terah|Haran]] died== in his native land, in [[ur-city|Ur of the Chaldeans]]",
		},
		"two in one verse": {
			highlighted: highlights.Verse{Verse: 28, Highlights: []string{"died", "native land"}},
			want:        "[[haran-son-of-terah|Haran]] ==died== in his ==native land==, in [[ur-city|Ur of the Chaldeans]]",
		},
		"partway through a link": {
			highlighted: highlights.Verse{Verse: 28, Highlights: []string{"in Ur"}},
			wantErr:     `verse 28: words not found: "Ur of the Chaldeans"`,
		},
		"not in the verse": {
			highlighted: highlights.Verse{Verse: 28, Highlights: []string{"Haran passed away"}},
			wantErr:     `verse 28: highlight not found: "Haran passed away"`,
		},
		"in a verse the chapter lacks": {
			highlighted: highlights.Verse{Verse: 33, Highlights: []string{"Haran died"}},
			wantErr:     `verse 33: highlight not found: "Haran died"`,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			made, err := newVerses(verses, []highlights.Verse{test.highlighted}, links)
			if test.wantErr != "" {
				require.EqualError(t, err, test.wantErr)

				return
			}

			require.NoError(t, err)
			require.Len(t, made, 1)
			assert.Equal(t, test.want, made[0].Text)
		})
	}
}

func TestAddLinks(t *testing.T) {
	terah := decision.Link{Words: "Terah", Name: "Terah (son of Nahor)"}

	tests := map[string]struct {
		text  string
		links []decision.Link
		want  string
	}{
		"the same word twice": {
			"the account of Terah. Terah became the father of Abram",
			[]decision.Link{terah, terah},
			"the account of [[terah-son-of-nahor|Terah]]. [[terah-son-of-nahor|Terah]] became the father of Abram",
		},
		"the same word for two entries": {
			"Haran died before they came to Haran.",
			[]decision.Link{{Words: "Haran", Name: "Haran (son of Terah)"}, {Words: "Haran", Name: "Haran (city)"}},
			"[[haran-son-of-terah|Haran]] died before they came to [[haran-city|Haran]].",
		},
		"left plain": {
			"Terah and Terah",
			[]decision.Link{{Words: "Terah"}, terah},
			"Terah and [[terah-son-of-nahor|Terah]]",
		},
		"after a longer word": {
			"Urim and Ur",
			[]decision.Link{{Words: "Ur", Name: "Ur (city)"}},
			"Urim and [[ur-city|Ur]]",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			text, _, err := addLinks(test.text, test.links)
			require.NoError(t, err)
			assert.Equal(t, test.want, text)
		})
	}
}

func TestNewCrossReferences(t *testing.T) {
	references, err := newCrossReferences([]brief.Verse{
		{Number: "1", RelatedVerses: []brief.RelatedVerse{
			{Link: "[[acts-2#^v6|Acts 2:6]]", Score: 16},
			{Link: "[[genesis-11#^v9|Genesis 11:9]]", Score: 0},
		}},
		{Number: "2"},
		{Number: "3", RelatedVerses: []brief.RelatedVerse{{Link: "[[isaiah-41#^v6|Isaiah 41:6–7]]", Score: -3}}},
	})
	require.NoError(t, err)
	assert.Equal(t, []model.CrossReference{
		{Verse: "1", Link: model.Link{Note: "acts-2", Verse: "v6", Text: "Acts 2:6"}, Score: new(16)},
		{Verse: "1", Link: model.Link{Note: "genesis-11", Verse: "v9", Text: "Genesis 11:9"}, Score: new(0)},
		{Verse: "3", Link: model.Link{Note: "isaiah-41", Verse: "v6", Text: "Isaiah 41:6–7"}, Score: new(-3)},
	}, references)

	_, err = newCrossReferences([]brief.Verse{{Number: "1", RelatedVerses: []brief.RelatedVerse{{Link: "Acts 2:6"}}}})
	require.EqualError(t, err, `verse 1: not a link: "Acts 2:6"`)
}

func TestChapterMapping(t *testing.T) {
	allMappings, err := mappings.Load(os.DirFS("mappings"))
	require.NoError(t, err)

	document, err := newDocument(brief.Brief{Chapter: "Genesis 11"}, &decisions.Decisions{})
	require.NoError(t, err)

	fields, err := mapFields(document, nil, allMappings.Chapter)
	require.NoError(t, err)
	assert.JSONEq(t, `{"aliases": ["Genesis 11"]}`, string(fields))
}
