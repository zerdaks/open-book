package sources

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Book is one book of the Bible, with the name each source gives it.
type Book struct {
	// OSIS is the book's OSIS code, such as "Gen", used by Theographic and
	// OpenBible.info, and the code Ref uses.
	OSIS string
	// TIPNR is TIPNR's code, such as "Gen" or "Exo".
	TIPNR string
	// BSB is the Berean Standard Bible's name, such as "Genesis" or "Psalm".
	BSB string
}

// Name returns the book's readable name in the vault: the Berean Standard
// Bible's, except that the conventions call the Song of Solomon the Song of
// Songs.
func (b Book) Name() string {
	if b.OSIS == "Song" {
		return "Song of Songs"
	}

	return b.BSB
}

// Slug returns the slug of the book's readable name, such as "1-samuel".
func (b Book) Slug() string {
	return strings.ReplaceAll(strings.ToLower(b.Name()), " ", "-")
}

// BookOf returns the book with an OSIS code, such as "Gen".
func BookOf(osis string) (Book, bool) {
	b, ok := byOSIS[osis]

	return b, ok
}

// Books lists the 66 books in canonical order.
var Books = []Book{
	{"Gen", "Gen", "Genesis"}, {"Exod", "Exo", "Exodus"}, {"Lev", "Lev", "Leviticus"},
	{"Num", "Num", "Numbers"}, {"Deut", "Deu", "Deuteronomy"}, {"Josh", "Jos", "Joshua"},
	{"Judg", "Jdg", "Judges"}, {"Ruth", "Rut", "Ruth"}, {"1Sam", "1Sa", "1 Samuel"},
	{"2Sam", "2Sa", "2 Samuel"}, {"1Kgs", "1Ki", "1 Kings"}, {"2Kgs", "2Ki", "2 Kings"},
	{"1Chr", "1Ch", "1 Chronicles"}, {"2Chr", "2Ch", "2 Chronicles"}, {"Ezra", "Ezr", "Ezra"},
	{"Neh", "Neh", "Nehemiah"}, {"Esth", "Est", "Esther"}, {"Job", "Job", "Job"},
	{"Ps", "Psa", "Psalm"}, {"Prov", "Pro", "Proverbs"}, {"Eccl", "Ecc", "Ecclesiastes"},
	{"Song", "Sng", "Song of Solomon"}, {"Isa", "Isa", "Isaiah"}, {"Jer", "Jer", "Jeremiah"},
	{"Lam", "Lam", "Lamentations"}, {"Ezek", "Ezk", "Ezekiel"}, {"Dan", "Dan", "Daniel"},
	{"Hos", "Hos", "Hosea"}, {"Joel", "Jol", "Joel"}, {"Amos", "Amo", "Amos"},
	{"Obad", "Oba", "Obadiah"}, {"Jonah", "Jon", "Jonah"}, {"Mic", "Mic", "Micah"},
	{"Nah", "Nam", "Nahum"}, {"Hab", "Hab", "Habakkuk"}, {"Zeph", "Zep", "Zephaniah"},
	{"Hag", "Hag", "Haggai"}, {"Zech", "Zec", "Zechariah"}, {"Mal", "Mal", "Malachi"},
	{"Matt", "Mat", "Matthew"}, {"Mark", "Mrk", "Mark"}, {"Luke", "Luk", "Luke"},
	{"John", "Jhn", "John"}, {"Acts", "Act", "Acts"}, {"Rom", "Rom", "Romans"},
	{"1Cor", "1Co", "1 Corinthians"}, {"2Cor", "2Co", "2 Corinthians"}, {"Gal", "Gal", "Galatians"},
	{"Eph", "Eph", "Ephesians"}, {"Phil", "Php", "Philippians"}, {"Col", "Col", "Colossians"},
	{"1Thess", "1Th", "1 Thessalonians"}, {"2Thess", "2Th", "2 Thessalonians"},
	{"1Tim", "1Ti", "1 Timothy"}, {"2Tim", "2Ti", "2 Timothy"}, {"Titus", "Tit", "Titus"},
	{"Phlm", "Phm", "Philemon"}, {"Heb", "Heb", "Hebrews"}, {"Jas", "Jas", "James"},
	{"1Pet", "1Pe", "1 Peter"}, {"2Pet", "2Pe", "2 Peter"}, {"1John", "1Jn", "1 John"},
	{"2John", "2Jn", "2 John"}, {"3John", "3Jn", "3 John"}, {"Jude", "Jud", "Jude"},
	{"Rev", "Rev", "Revelation"},
}

// Books by each source's name for them.
var (
	byOSIS = booksBy(func(b Book) string { return b.OSIS }, nil)
	byBSB  = booksBy(func(b Book) string { return b.BSB }, nil)
	// TIPNR writes a few references with other codes.
	byTIPNR = booksBy(func(b Book) string { return b.TIPNR }, map[string]string{"Jam": "Jas", "Ezra": "Ezra"})
)

// booksBy indexes Books by key, and by each other name in others, which maps
// a name to a book's OSIS code.
func booksBy(key func(Book) string, others map[string]string) map[string]Book {
	m := make(map[string]Book, len(Books)+len(others))
	osis := make(map[string]Book, len(Books))

	for _, b := range Books {
		m[key(b)] = b
		osis[b.OSIS] = b
	}

	for name, code := range others {
		m[name] = osis[code]
	}

	return m
}

// Ref is a reference to one verse.
type Ref struct {
	// Book is the book's OSIS code, such as "Gen".
	Book    string
	Chapter int
	Verse   int
}

// String returns the reference in OSIS form, such as "Gen.12.4".
func (r Ref) String() string {
	return fmt.Sprintf("%s.%d.%d", r.Book, r.Chapter, r.Verse)
}

var errRef = errors.New("not a verse reference")

// ParseOSIS reads a reference such as "Gen.12.4".
func ParseOSIS(s string) (Ref, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Ref{}, fmt.Errorf("%w: %q", errRef, s)
	}

	if _, ok := byOSIS[parts[0]]; !ok {
		return Ref{}, fmt.Errorf("%w: unknown book in %q", errRef, s)
	}

	return refFrom(parts[0], parts[1], parts[2], s)
}

// parseBSB reads a reference such as "Genesis 12:4" or "1 Samuel 17:4".
func parseBSB(s string) (Ref, error) {
	i := strings.LastIndexByte(s, ' ')
	if i < 0 {
		return Ref{}, fmt.Errorf("%w: %q", errRef, s)
	}

	book, ok := byBSB[s[:i]]
	if !ok {
		return Ref{}, fmt.Errorf("%w: unknown book in %q", errRef, s)
	}

	chapter, verse, ok := strings.Cut(s[i+1:], ":")
	if !ok {
		return Ref{}, fmt.Errorf("%w: %q", errRef, s)
	}

	return refFrom(book.OSIS, chapter, verse, s)
}

// parseTIPNR reads a reference such as "Gen.12.4a", where a letter marks
// which mention of the name in the verse is meant: a for the first, b for
// the second. occurrence is 0 when there is no letter.
func parseTIPNR(s string) (Ref, int, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Ref{}, 0, fmt.Errorf("%w: %q", errRef, s)
	}

	book, ok := byTIPNR[parts[0]]
	if !ok {
		return Ref{}, 0, fmt.Errorf("%w: unknown book in %q", errRef, s)
	}

	verse, occurrence := parts[2], 0
	if n := len(verse); n > 0 && verse[n-1] >= 'a' && verse[n-1] <= 'z' {
		occurrence = int(verse[n-1]-'a') + 1
		verse = verse[:n-1]
	}

	// TIPNR numbers a psalm's title as verse 0. The Berean Standard Bible
	// prints the title at the start of verse 1, so a name in the title is
	// in verse 1. Every other verse is numbered alike.
	if verse == "0" {
		verse = "1"
	}

	ref, err := refFrom(book.OSIS, parts[1], verse, s)

	return ref, occurrence, err
}

func refFrom(book, chapter, verse, s string) (Ref, error) {
	c, err := strconv.Atoi(chapter)
	if err != nil || c < 1 {
		return Ref{}, fmt.Errorf("%w: chapter in %q", errRef, s)
	}

	v, err := strconv.Atoi(verse)
	if err != nil || v < 1 {
		return Ref{}, fmt.Errorf("%w: verse in %q", errRef, s)
	}

	return Ref{Book: book, Chapter: c, Verse: v}, nil
}
