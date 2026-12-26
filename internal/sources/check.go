package sources

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

var (
	errNoVerse        = errors.New("not a verse of the Bible text")
	errNoPerson       = errors.New("link to a person who is not in Theographic's people")
	errNoPlace        = errors.New("link to a place that is not in Theographic's places")
	errNoGroup        = errors.New("link to a group that is not in Theographic's groups")
	errNoEvent        = errors.New("link to an event that is not in Theographic's events")
	errNoVerseEntry   = errors.New("link to a verse that is not in Theographic's verses")
	errNoAncientPlace = errors.New("link to a place that is not in OpenBible.info's ancient places")
	errNoSite         = errors.New("site is not in OpenBible.info's modern or ancient places")
)

// Check returns the first rule that the sources break.
func (s *Sources) Check() error {
	rules := []func() error{
		s.crossReferenceVersesAreReal,
		s.theographicVersesAreReal,
		s.ancientPlaceVersesAreReal,
		s.tipnrVersesAreReal,
		s.birthAndDeathPlacesAreReal,
		s.personGroupsAreReal,
		s.personVersesAreReal,
		s.placeVersesAreReal,
		s.groupMembersAreReal,
		s.eventParticipantsAreReal,
		s.eventGroupsAreReal,
		s.eventLocationsAreReal,
		s.eventVersesAreReal,
		s.versePeopleAreReal,
		s.verseGroupsAreReal,
		s.versePlacesAreReal,
		s.verseEventsAreReal,
		s.openBibleLinksAreReal,
		s.ancientPlaceSitesAreReal,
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

				if verseID, _ := TIPNRVerse(verse); !verses[verseID] {
					return fmt.Errorf("tipnr.txt: %s: %w: %q", id, errNoVerse, verse)
				}
			}
		}
	}

	return nil
}

// TIPNRVerse returns "Exod.7.10" and "b" for TIPNR's "Exo.7.10b", its second use there.
func TIPNRVerse(verse string) (string, string) {
	book, rest, _ := strings.Cut(verse, ".")
	number := strings.TrimRight(rest, "abcde")

	return tipnrBooks[book] + "." + number, strings.TrimPrefix(rest, number)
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

func (s *Sources) personGroupsAreReal() error {
	links := map[string][]string{}
	for id, person := range s.TheographicPeople {
		links[id] = person.Fields.MemberOf
	}

	return linksAreReal("theographic-people.json", links, s.TheographicGroups, errNoGroup)
}

func (s *Sources) personVersesAreReal() error {
	links := map[string][]string{}
	for id, person := range s.TheographicPeople {
		links[id] = person.Fields.Verses
	}

	return linksAreReal("theographic-people.json", links, s.TheographicVerses, errNoVerseEntry)
}

func (s *Sources) placeVersesAreReal() error {
	links := map[string][]string{}
	for id, place := range s.TheographicPlaces {
		links[id] = place.Fields.Verses
	}

	return linksAreReal("theographic-places.json", links, s.TheographicVerses, errNoVerseEntry)
}

func (s *Sources) groupMembersAreReal() error {
	links := map[string][]string{}
	for id, group := range s.TheographicGroups {
		links[id] = group.Fields.Members
	}

	return linksAreReal("theographic-people-groups.json", links, s.TheographicPeople, errNoPerson)
}

func (s *Sources) eventParticipantsAreReal() error {
	links := map[string][]string{}
	for id, event := range s.TheographicEvents {
		links[id] = event.Fields.Participants
	}

	return linksAreReal("theographic-events.json", links, s.TheographicPeople, errNoPerson)
}

func (s *Sources) eventGroupsAreReal() error {
	links := map[string][]string{}
	for id, event := range s.TheographicEvents {
		links[id] = event.Fields.Groups
	}

	return linksAreReal("theographic-events.json", links, s.TheographicGroups, errNoGroup)
}

func (s *Sources) eventLocationsAreReal() error {
	links := map[string][]string{}
	for id, event := range s.TheographicEvents {
		links[id] = event.Fields.Locations
	}

	return linksAreReal("theographic-events.json", links, s.TheographicPlaces, errNoPlace)
}

func (s *Sources) eventVersesAreReal() error {
	links := map[string][]string{}
	for id, event := range s.TheographicEvents {
		links[id] = event.Fields.Verses
	}

	return linksAreReal("theographic-events.json", links, s.TheographicVerses, errNoVerseEntry)
}

func (s *Sources) versePeopleAreReal() error {
	links := map[string][]string{}
	for id, verse := range s.TheographicVerses {
		links[id] = verse.Fields.People
	}

	return linksAreReal("theographic-verses.json", links, s.TheographicPeople, errNoPerson)
}

func (s *Sources) verseGroupsAreReal() error {
	links := map[string][]string{}
	for id, verse := range s.TheographicVerses {
		links[id] = verse.Fields.Groups
	}

	return linksAreReal("theographic-verses.json", links, s.TheographicGroups, errNoGroup)
}

func (s *Sources) versePlacesAreReal() error {
	links := map[string][]string{}
	for id, verse := range s.TheographicVerses {
		links[id] = verse.Fields.Places
	}

	return linksAreReal("theographic-verses.json", links, s.TheographicPlaces, errNoPlace)
}

func (s *Sources) verseEventsAreReal() error {
	links := map[string][]string{}
	for id, verse := range s.TheographicVerses {
		links[id] = verse.Fields.Events
	}

	return linksAreReal("theographic-verses.json", links, s.TheographicEvents, errNoEvent)
}

// openBibleLinksAreReal checks that each of Theographic's places with an OpenBible.info link
// leads to one of the ancient places. The link ends in the place's ID.
func (s *Sources) openBibleLinksAreReal() error {
	links := map[string][]string{}

	for id, place := range s.TheographicPlaces {
		if place.Fields.OpenBibleURI != "" {
			links[id] = []string{path.Base(place.Fields.OpenBibleURI)}
		}
	}

	return linksAreReal("theographic-places.json", links, s.AncientPlaces, errNoAncientPlace)
}

// ancientPlaceSitesAreReal checks that every site of the ancient places is one of the modern
// or ancient places. It skips sites with a label, such as "not_a_place", instead
// of an ID.
func (s *Sources) ancientPlaceSitesAreReal() error {
	for _, id := range slices.Sorted(maps.Keys(s.AncientPlaces)) {
		for _, site := range s.AncientPlaces[id].Sites {
			if site.ID == "" && site.Special != "" {
				continue
			}

			_, modern := s.ModernPlaces[site.ID]
			_, ancient := s.AncientPlaces[site.ID]

			if !modern && !ancient {
				return fmt.Errorf("geocoding-ancient.jsonl: %s: %w: %q", id, errNoSite, site.ID)
			}
		}
	}

	return nil
}

// linksAreReal checks that each entry's links lead to one of the targets. missing is the
// error if one does not.
func linksAreReal[T any](file string, links map[string][]string, targets map[string]T, missing error) error {
	for _, id := range slices.Sorted(maps.Keys(links)) {
		for _, link := range links[id] {
			if _, ok := targets[link]; !ok {
				return fmt.Errorf("%s: %s: %w: %q", file, id, missing, link)
			}
		}
	}

	return nil
}

// verses returns the ID of every verse in the Bible text, such as "Gen.12.1".
func (s *Sources) verses() map[string]bool {
	verses := make(map[string]bool, len(s.BibleText))

	for _, verse := range s.BibleText {
		verses[fmt.Sprintf("%s.%d.%s", verse.Chapter.Book.Code, verse.Chapter.Number, verse.Number)] = true
	}

	return verses
}
