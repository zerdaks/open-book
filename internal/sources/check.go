package sources

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

var errNoVerse = errors.New("not a verse of the Bible text")

// Check returns the first rule that the sources break.
func (s *Sources) Check() error {
	rules := []func() error{
		s.crossReferenceVersesAreReal,
		s.theographicVersesAreReal,
		s.ancientPlaceVersesAreReal,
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

// verses returns the ID of every verse in the Bible text, such as "Gen.12.1".
func (s *Sources) verses() map[string]bool {
	verses := make(map[string]bool, len(s.BibleText))

	for _, verse := range s.BibleText {
		verses[fmt.Sprintf("%s.%d.%d", verse.Chapter.Book.Code, verse.Chapter.Number, verse.Number)] = true
	}

	return verses
}
