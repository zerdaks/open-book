package pages

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

func TestNewClaim(t *testing.T) {
	all := &notes.Notes{
		Claims: map[string]model.Claim{
			"babylon": {
				Aliases:                       model.Aliases{"Babylon means Confusion", "Babel means Confusion"},
				StatedIn:                      model.Link{Note: "city-of-god", Text: "City of God"},
				SectionVerseParagraphOrClause: "16.4",
				MainSubject: []model.Link{
					{Note: "genesis-11", Verse: "v9", Text: "Genesis 11:9"},
					{Note: "genesis-10", Verse: "v10", Text: "Genesis 10:10"},
				},
				Explanation:    "Augustine gives Babel its later name.",
				DescribedAtURL: []string{"[A talk on Babel, YouTube](https://www.youtube.com/watch?v=1)"},
				Text:           "This city is Babylon. ==For Babylon means Confusion.==",
			},
			"giants": {
				Aliases:                       model.Aliases{"Giants were angels' sons"},
				StatedIn:                      model.Link{Note: "enoch", Text: "Book of Enoch"},
				SectionVerseParagraphOrClause: "7",
				MainSubject:                   []model.Link{{Note: "genesis-6", Verse: "v4", Text: "Genesis 6:4"}},
				Explanation:                   "Genesis doesn't say who they were.",
			},
		},
		Works: map[string]model.Work{
			"city-of-god": {
				Author:   "Augustine of Hippo",
				Tags:     []string{"tradition/christian", "tradition/christian/catholic"},
				Wikidata: "Q1",
				Sources:  []string{"[Marcus Dods (1871), Project Gutenberg](https://www.gutenberg.org/ebooks/45305)"},
			},
			"enoch": {Tags: []string{"tradition/jewish"}},
		},
		Chapters: map[string]model.Chapter{"genesis-11": {}},
	}

	assert.Equal(t, Claim{
		Name:        "Babylon means Confusion",
		OtherNames:  []string{"Babel means Confusion"},
		Work:        "City of God 16.4, Augustine of Hippo",
		Tags:        []string{"tradition/christian", "tradition/christian/catholic"},
		Verses:      []Link{{Name: "Genesis 11:9", Href: "/bible/genesis/11/#v9"}, {Name: "Genesis 10:10"}},
		Explanation: "Augustine gives Babel its later name.",
		Passage:     []VersePart{{Text: "This city is Babylon. "}, {Text: "For Babylon means Confusion.", Highlighted: true}},
		DescribedAt: []Link{{Name: "A talk on Babel, YouTube", Href: "https://www.youtube.com/watch?v=1"}},
		Wikidata:    "Q1",
		Sources:     []Link{{Name: "Marcus Dods (1871), Project Gutenberg", Href: "https://www.gutenberg.org/ebooks/45305"}},
	}, NewClaim(all, "babylon"))

	// Only what the notes must have: the lists are empty, not nil.
	assert.Equal(t, Claim{
		Name:        "Giants were angels' sons",
		OtherNames:  []string{},
		Work:        "Book of Enoch 7",
		Tags:        []string{"tradition/jewish"},
		Verses:      []Link{{Name: "Genesis 6:4"}},
		Explanation: "Genesis doesn't say who they were.",
		Passage:     []VersePart{},
		DescribedAt: []Link{},
		Sources:     []Link{},
	}, NewClaim(all, "giants"))
}
