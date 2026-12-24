package decision

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var (
	errTwoBooks  = errors.New("verses span two books")
	errBackwards = errors.New("verses run backwards")
)

type Event struct {
	TheographicID OneOrMore   `yaml:"theographic_id"`
	Wikipedia     string      `yaml:"wikipedia"`
	Verses        OneOrMore   `yaml:"verses"` // "Gen.15.7-21"
	Wikidata      string      `yaml:"wikidata"`
	Certainty     string      `yaml:"certainty"`
	Choose        EventChoice `yaml:"choose"`
}

// EventChoice settles a property where the sources disagree. An empty list leaves
// the property out of the note.
type EventChoice struct {
	PartOf      []string `yaml:"part_of"`
	Participant []string `yaml:"participant"`
	Location    []string `yaml:"location"`
	TimePeriod  []string `yaml:"time_period"`
	Follows     []string `yaml:"follows"`
	PointInTime []string `yaml:"point_in_time"`
	StartTime   []string `yaml:"start_time"`
	EndTime     []string `yaml:"end_time"`
}

// checkVerses checks what the schema cannot, since it compares the ends of a passage.
func (e Event) checkVerses() error {
	for _, passage := range e.Verses {
		first, last, err := ends(passage)
		if err != nil {
			return err
		}

		if first.book != last.book {
			return fmt.Errorf("%w: %q", errTwoBooks, passage)
		}

		if last.chapter < first.chapter || last.chapter == first.chapter && last.number < first.number {
			return fmt.Errorf("%w: %q", errBackwards, passage)
		}
	}

	return nil
}

// verse is one end of a passage, such as "Gen.15.7".
type verse struct {
	book    string
	chapter int
	number  int
}

// ends returns the first and last verse of a passage, which are the same if it is
// one verse. The schema has checked its form.
func ends(passage string) (verse, verse, error) {
	from, to, ranged := strings.Cut(passage, "-")
	if !ranged {
		to = from
	}

	start, end := strings.Split(from, "."), strings.Split(to, ".")

	// The last verse leaves out what it shares with the first: "Gen.15.7-21".
	end = slices.Concat(start[:len(start)-len(end)], end)

	first, err := newVerse(start)
	if err != nil {
		return verse{}, verse{}, err
	}

	last, err := newVerse(end)

	return first, last, err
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
