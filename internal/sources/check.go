package sources

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

var (
	errNoVerse = errors.New("not a verse of the Bible text")
	errNoPlace = errors.New("link to a place that is not in Theographic's places")
)

// Check returns the first rule that the sources break.
func (s *Sources) Check() error {
	rules := []func() error{
		s.crossReferenceVersesAreReal,
		s.theographicVersesAreReal,
		s.ancientPlaceVersesAreReal,
		s.tipnrVersesAreReal,
		s.birthAndDeathPlacesAreReal,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// crossReferenceVersesAreReal checks that every verse in the cross-references is in the
// Bible text. For a range of verses, it checks the first and the last.
func (s *Sources) crossReferenceVersesAreReal() error {
	verses := s.verses()

	for _, from := range slices.Sorted(maps.Keys(s.CrossReferences)) {
		for _, crossReference := range s.CrossReferences[from] {
			for _, verse := range []string{from, crossReference.ToFirst, crossReference.ToLast} {
				if !verses[verse] {
					return fmt.Errorf("cross-references.zip: %s: %w: %q", from, errNoVerse, verse)
				}
			}
		}
	}

	return nil
}

// theographicVersesAreReal checks that every verse in Theographic is in the Bible text.
func (s *Sources) theographicVersesAreReal() error {
	verses := s.verses()

	for _, id := range slices.Sorted(maps.Keys(s.TheographicVerses)) {
		if verse := s.TheographicVerses[id].Fields.OSISRef; !verses[verse] {
			return fmt.Errorf("theographic-verses.json: %s: %w: %q", id, errNoVerse, verse)
		}
	}

	return nil
}

// ancientPlaceVersesAreReal checks that every verse in the ancient places is in the Bible text.
func (s *Sources) ancientPlaceVersesAreReal() error {
	verses := s.verses()

	for _, id := range slices.Sorted(maps.Keys(s.AncientPlaces)) {
		for _, verse := range s.AncientPlaces[id].Verses {
			if !verses[verse.OSIS] {
				return fmt.Errorf("geocoding-ancient.jsonl: %s: %w: %q", id, errNoVerse, verse.OSIS)
			}
		}
	}

	return nil
}

// tipnrVersesAreReal checks that every verse in TIPNR's forms is in the Bible text. It
// skips the Septuagint's verses, such as "LXX.Est.3.1".
func (s *Sources) tipnrVersesAreReal() error {
	verses := s.verses()

	for _, id := range slices.Sorted(maps.Keys(s.TIPNR)) {
		for _, form := range s.TIPNR[id].Forms {
			for _, verse := range form.Verses {
				if strings.HasPrefix(verse, "LXX.") {
					continue
				}

				if !verses[tipnrVerseID(verse)] {
					return fmt.Errorf("tipnr.txt: %s: %w: %q", id, errNoVerse, verse)
				}
			}
		}
	}

	return nil
}

// tipnrVerseID returns "Exod.7.10" for TIPNR's "Exo.7.10b".
func tipnrVerseID(verse string) string {
	book, number, _ := strings.Cut(verse, ".")

	return tipnrBooks[book] + "." + strings.TrimRight(number, "abcde")
}

// birthAndDeathPlacesAreReal checks that the birth place and death place of each of
// Theographic's people are in Theographic's places.
func (s *Sources) birthAndDeathPlacesAreReal() error {
	for _, id := range slices.Sorted(maps.Keys(s.TheographicPeople)) {
		person := s.TheographicPeople[id].Fields

		for _, place := range slices.Concat(person.BirthPlace, person.DeathPlace) {
			if _, ok := s.TheographicPlaces[place]; !ok {
				return fmt.Errorf("theographic-people.json: %s: %w: %q", id, errNoPlace, place)
			}
		}
	}

	return nil
}

// verses returns the ID of every verse in the Bible text, such as "Gen.12.1".
func (s *Sources) verses() map[string]bool {
	verses := make(map[string]bool, len(s.BibleText))

	for _, verse := range s.BibleText {
		verses[fmt.Sprintf("%s.%d.%d", verse.Chapter.Book.Code, verse.Chapter.Number, verse.Number)] = true
	}

	return verses
}
