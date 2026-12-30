package notes

import (
	"cmp"
	"slices"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/model"
)

// firstVerse needs at least one verse, as the schema gives every border and event.
func firstVerse(verses []model.Link) model.Link {
	return slices.MinFunc(verses, compareVerses)
}

// compareVerses compares two links to verses in Bible order.
func compareVerses(a, b model.Link) int {
	chapterA, _ := bible.ParseChapter(a.Note)
	chapterB, _ := bible.ParseChapter(b.Note)
	verseA, _ := a.Verses()
	verseB, _ := b.Verses()

	return cmp.Or(chapterA.Compare(chapterB), cmp.Compare(verseA, verseB))
}
