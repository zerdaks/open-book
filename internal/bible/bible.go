// Package bible lists the books of the Bible and names their chapters.
package bible

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Book is one book of the Bible.
type Book struct {
	Name     string // "1 Samuel"
	Code     string // "1Sam", as most sources write it
	Chapters int
}

// Books lists the 66 books in order.
var Books = []Book{
	{"Genesis", "Gen", 50},
	{"Exodus", "Exod", 40},
	{"Leviticus", "Lev", 27},
	{"Numbers", "Num", 36},
	{"Deuteronomy", "Deut", 34},
	{"Joshua", "Josh", 24},
	{"Judges", "Judg", 21},
	{"Ruth", "Ruth", 4},
	{"1 Samuel", "1Sam", 31},
	{"2 Samuel", "2Sam", 24},
	{"1 Kings", "1Kgs", 22},
	{"2 Kings", "2Kgs", 25},
	{"1 Chronicles", "1Chr", 29},
	{"2 Chronicles", "2Chr", 36},
	{"Ezra", "Ezra", 10},
	{"Nehemiah", "Neh", 13},
	{"Esther", "Esth", 10},
	{"Job", "Job", 42},
	{"Psalm", "Ps", 150},
	{"Proverbs", "Prov", 31},
	{"Ecclesiastes", "Eccl", 12},
	{"Song of Solomon", "Song", 8},
	{"Isaiah", "Isa", 66},
	{"Jeremiah", "Jer", 52},
	{"Lamentations", "Lam", 5},
	{"Ezekiel", "Ezek", 48},
	{"Daniel", "Dan", 12},
	{"Hosea", "Hos", 14},
	{"Joel", "Joel", 3},
	{"Amos", "Amos", 9},
	{"Obadiah", "Obad", 1},
	{"Jonah", "Jonah", 4},
	{"Micah", "Mic", 7},
	{"Nahum", "Nah", 3},
	{"Habakkuk", "Hab", 3},
	{"Zephaniah", "Zeph", 3},
	{"Haggai", "Hag", 2},
	{"Zechariah", "Zech", 14},
	{"Malachi", "Mal", 4},
	{"Matthew", "Matt", 28},
	{"Mark", "Mark", 16},
	{"Luke", "Luke", 24},
	{"John", "John", 21},
	{"Acts", "Acts", 28},
	{"Romans", "Rom", 16},
	{"1 Corinthians", "1Cor", 16},
	{"2 Corinthians", "2Cor", 13},
	{"Galatians", "Gal", 6},
	{"Ephesians", "Eph", 6},
	{"Philippians", "Phil", 4},
	{"Colossians", "Col", 4},
	{"1 Thessalonians", "1Thess", 5},
	{"2 Thessalonians", "2Thess", 3},
	{"1 Timothy", "1Tim", 6},
	{"2 Timothy", "2Tim", 4},
	{"Titus", "Titus", 3},
	{"Philemon", "Phlm", 1},
	{"Hebrews", "Heb", 13},
	{"James", "Jas", 5},
	{"1 Peter", "1Pet", 5},
	{"2 Peter", "2Pet", 3},
	{"1 John", "1John", 5},
	{"2 John", "2John", 1},
	{"3 John", "3John", 1},
	{"Jude", "Jude", 1},
	{"Revelation", "Rev", 22},
}

// Chapter is one chapter of a book.
type Chapter struct {
	Book   Book
	Number int
}

var errChapter = errors.New("not a chapter")

// ParseChapter reads the name of a chapter's note, such as "genesis-11".
func ParseChapter(name string) (Chapter, error) {
	chapter, ok := chaptersByName[name]
	if !ok {
		return Chapter{}, fmt.Errorf("%w: %q", errChapter, name)
	}

	return chapter, nil
}

// String returns the name of the chapter's note, such as "genesis-11".
func (c Chapter) String() string {
	return c.Book.slug() + "-" + strconv.Itoa(c.Number)
}

// Compare returns -1 if the chapter comes before other in the Bible, 1 if after, or 0.
func (c Chapter) Compare(other Chapter) int {
	return cmp.Compare(slices.Index(Chapters, c), slices.Index(Chapters, other))
}

// slug returns the book's name in a chapter's, such as "1-samuel".
func (b Book) slug() string {
	return strings.ReplaceAll(strings.ToLower(b.Name), " ", "-")
}
