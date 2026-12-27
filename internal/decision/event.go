package decision

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
)

var (
	errTwoBooks  = errors.New("verses span two books")
	errBackwards = errors.New("verses run backwards")
	errNoChapter = errors.New("verses name a chapter that does not exist")
)

type Event struct {
	TheographicID OneOrMore   `json:"theographic_id,omitzero" yaml:"theographic_id"`
	Wikipedia     string      `json:"wikipedia,omitzero"      yaml:"wikipedia"`
	Verses        OneOrMore   `json:"verses,omitzero"         yaml:"verses"` // "Gen.15.7-21"
	Wikidata      string      `json:"wikidata,omitzero"       yaml:"wikidata"`
	Certainty     string      `json:"certainty,omitzero"      yaml:"certainty"`
	PartOf        string      `json:"part_of,omitzero"        yaml:"part_of"`     // "[[exodus-from-egypt]]"
	Participant   []string    `json:"participant,omitzero"    yaml:"participant"` // "[[abraham]]"
	Location      []string    `json:"location,omitzero"       yaml:"location"`    // "[[ur-city]]"
	TimePeriod    string      `json:"time_period,omitzero"    yaml:"time_period"` // "[[lifetime-of-abraham]]"
	Follows       string      `json:"follows,omitzero"        yaml:"follows"`     // "[[birth-of-terah]]"
	Choose        EventChoice `json:"choose,omitzero"         yaml:"choose"`
}

// EventChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type EventChoice struct {
	PartOf      []string `json:"part_of,omitzero"       yaml:"part_of"`
	Participant []string `json:"participant,omitzero"   yaml:"participant"`
	Location    []string `json:"location,omitzero"      yaml:"location"`
	TimePeriod  []string `json:"time_period,omitzero"   yaml:"time_period"`
	Follows     []string `json:"follows,omitzero"       yaml:"follows"`
	PointInTime []string `json:"point_in_time,omitzero" yaml:"point_in_time"`
	StartTime   []string `json:"start_time,omitzero"    yaml:"start_time"`
	EndTime     []string `json:"end_time,omitzero"      yaml:"end_time"`
}

// HasVersesIn returns true if any of the event's own verses are in the chapter. An event that is
// in Theographic has none of its own.
func (e Event) HasVersesIn(chapter bible.Chapter) (bool, error) {
	for _, text := range e.Verses {
		passage, err := newPassage(text)
		if err != nil {
			return false, err
		}

		if passage.isIn(chapter) {
			return true, nil
		}
	}

	return false, nil
}

// FirstAndLastVerses returns the two ends of each of the event's own passages: "Gen.15.7" and
// "Gen.15.21" for "Gen.15.7-21".
func (e Event) FirstAndLastVerses() ([]string, error) {
	var verses []string

	for _, text := range e.Verses {
		passage, err := newPassage(text)
		if err != nil {
			return nil, err
		}

		verses = append(verses, passage.first.String(), passage.last.String())
	}

	return verses, nil
}

// checkVerses checks what the schema cannot.
func (e Event) checkVerses() error {
	for _, text := range e.Verses {
		passage, err := newPassage(text)
		if err != nil {
			return err
		}

		if err := passage.check(); err != nil {
			return fmt.Errorf("%w: %q", err, text)
		}
	}

	return nil
}

// passage is a range of verses, such as "Gen.15.7-21", or one verse twice.
type passage struct {
	first, last verse
}

// verse is one end of a passage, such as "Gen.15.7".
type verse struct {
	book    string
	chapter int
	number  int
}

// check returns the first rule that the passage breaks.
func (p passage) check() error {
	rules := []func() error{
		p.isInOneBook,
		p.runsForwards,
		p.chaptersExist,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// isIn returns true for every chapter from the passage's first to its last.
func (p passage) isIn(chapter bible.Chapter) bool {
	return p.first.book == chapter.Book.Code && p.first.chapter <= chapter.Number && chapter.Number <= p.last.chapter
}

func (p passage) isInOneBook() error {
	if p.first.book != p.last.book {
		return errTwoBooks
	}

	return nil
}

func (p passage) runsForwards() error {
	if p.last.chapter < p.first.chapter || p.last.chapter == p.first.chapter && p.last.number < p.first.number {
		return errBackwards
	}

	return nil
}

func (p passage) chaptersExist() error {
	if !p.first.chapterExists() || !p.last.chapterExists() {
		return errNoChapter
	}

	return nil
}

func (v verse) String() string {
	return fmt.Sprintf("%s.%d.%d", v.book, v.chapter, v.number)
}

func (v verse) chapterExists() bool {
	for _, chapter := range bible.Chapters {
		if chapter.Book.Code == v.book && chapter.Number == v.chapter {
			return true
		}
	}

	return false
}

// newPassage reads "Gen.15.7-21". The schema has checked its form.
func newPassage(text string) (passage, error) {
	from, to, ranged := strings.Cut(text, "-")
	if !ranged {
		to = from
	}

	start, end := strings.Split(from, "."), strings.Split(to, ".")

	// The last verse leaves out what it shares with the first: "Gen.15.7-21".
	end = slices.Concat(start[:len(start)-len(end)], end)

	first, err := newVerse(start)
	if err != nil {
		return passage{}, err
	}

	last, err := newVerse(end)

	return passage{first, last}, err
}

// newVerse takes a book, a chapter and a verse number.
func newVerse(parts []string) (verse, error) {
	chapter, err := strconv.Atoi(parts[1])
	if err != nil {
		return verse{}, fmt.Errorf("chapter: %w", err)
	}

	number, err := strconv.Atoi(parts[2])
	if err != nil {
		return verse{}, fmt.Errorf("verse: %w", err)
	}

	return verse{parts[0], chapter, number}, nil
}
