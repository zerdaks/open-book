package notes

import (
	"cmp"
	"maps"
	"slices"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/model"
)

// BordersOf returns the borders of a region, in Bible order by the first verse
// each cites, then by file name.
func (n *Notes) BordersOf(region string) []model.Border {
	var borders []model.Border

	for _, name := range slices.Sorted(maps.Keys(n.Borders)) {
		if border := n.Borders[name]; border.BorderOf.Note == region {
			borders = append(borders, border)
		}
	}

	slices.SortStableFunc(borders, func(a, b model.Border) int {
		return compareVerses(firstVerse(a.Verses), firstVerse(b.Verses))
	})

	return borders
}

// firstVerse needs at least one verse, as the schema gives every border and event.
func firstVerse(verses []model.Link) model.Link {
	return slices.MinFunc(verses, compareVerses)
}

// compareVerses compares two links to verses in Bible order.
func compareVerses(a, b model.Link) int {
	chapterA, _ := bible.ParseChapter(a.Note) // Check refuses a link to no chapter
	chapterB, _ := bible.ParseChapter(b.Note)
	verseA, _ := a.Verses()
	verseB, _ := b.Verses()

	return cmp.Or(chapterA.Compare(chapterB), cmp.Compare(verseA, verseB))
}
