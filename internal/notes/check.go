package notes

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
)

var (
	errVerseLink = errors.New("link to a verse that does not exist")
	errFollows   = errors.New("dated before what it follows")
	errWrongType = errors.New("link to the wrong type of note")
	errOneSided  = errors.New("missing on the other note")
	errNoPlace   = errors.New("border place has no note")
	errStyle     = errors.New("style is already used")
)

// Check returns the first rule that the notes break between them.
func (n *Notes) Check() error {
	rules := []func() error{
		n.verseLinksAreReal,
		n.datesFollowInOrder,
		n.familyLinksAreToPeople,
		n.placeLinksAreToPlaces,
		n.spousesAreOnBothNotes,
		n.siblingsAreOnBothNotes,
		n.samePlacesAreOnBothNotes,
		n.borderPlacesHaveNotes,
		n.borderStylesDiffer,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// verseLinksAreReal allows a link to a chapter that has no note yet.
func (n *Notes) verseLinksAreReal() error {
	links := n.verseLinks()

	for _, name := range slices.Sorted(maps.Keys(links)) {
		for _, link := range links[name] {
			chapter, ok := n.Chapters[link.Note]
			if !ok && isChapter(link.Note) {
				continue
			}

			if !slices.ContainsFunc(chapter.Text.Verses, func(v model.Verse) bool { return v.ID == link.Verse }) {
				return fmt.Errorf("%s: %w: %q", name, errVerseLink, link.Note+"#^"+link.Verse)
			}
		}
	}

	return nil
}

// verseLinks returns each note's links to verses.
func (n *Notes) verseLinks() map[string][]model.Link {
	links := map[string][]model.Link{}

	for name, chapter := range n.Chapters {
		for _, link := range chapter.Text.Links() {
			if link.Verse != "" {
				links[name] = append(links[name], link)
			}
		}
	}

	for name, event := range n.Events {
		for _, verse := range event.Verses {
			links[name] = append(links[name], readProperty(verse))
		}
	}

	for name, border := range n.Borders {
		for _, verse := range border.Verses {
			links[name] = append(links[name], readProperty(verse))
		}
	}

	return links
}

// datesFollowInOrder allows a note, or the one it follows, to have no date.
func (n *Notes) datesFollowInOrder() error {
	years, follows := map[string]int{}, map[string]string{}

	for name, event := range n.Events {
		years[name] = cmp.Or(event.PointInTime, event.StartTime)
		follows[name] = linkName(event.Follows)
	}

	for name, period := range n.Periods {
		years[name] = cmp.Or(period.PointInTime, period.StartTime)
		follows[name] = linkName(period.Follows)
	}

	for _, name := range slices.Sorted(maps.Keys(follows)) {
		year, before := years[name], years[follows[name]]
		if year != 0 && before != 0 && year < before {
			return fmt.Errorf("%s: %w: %d, but %q is %d", name, errFollows, year, follows[name], before)
		}
	}

	return nil
}

func (n *Notes) familyLinksAreToPeople() error {
	isPerson := func(link string) bool {
		_, ok := n.Person(link)

		return ok
	}

	for _, name := range slices.Sorted(maps.Keys(n.People)) {
		person := n.People[name]

		err := n.areToType(name, isPerson,
			property{"father", []string{person.Father}},
			property{"mother", []string{person.Mother}},
			property{"spouse", person.Spouse},
			property{"sibling", person.Sibling},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func (n *Notes) placeLinksAreToPlaces() error {
	isPlace := func(link string) bool {
		_, ok := n.Place(link)

		return ok
	}

	for _, name := range slices.Sorted(maps.Keys(n.People)) {
		person := n.People[name]

		err := n.areToType(name, isPlace,
			property{"place_of_birth", []string{person.PlaceOfBirth}},
			property{"place_of_death", []string{person.PlaceOfDeath}},
		)
		if err != nil {
			return err
		}
	}

	for _, name := range slices.Sorted(maps.Keys(n.Places)) {
		place := n.Places[name]

		err := n.areToType(name, isPlace,
			property{"located_in", []string{place.LocatedIn}},
			property{"said_to_be_the_same_as", place.SaidToBeTheSameAs},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

type property struct {
	name  string
	links []string
}

// areToType allows a link to a note that does not exist yet.
func (n *Notes) areToType(note string, isType func(link string) bool, properties ...property) error {
	for _, p := range properties {
		for _, link := range p.links {
			if n.exists(link) && !isType(link) {
				return fmt.Errorf("%s: %w: %s %q", note, errWrongType, p.name, linkName(link))
			}
		}
	}

	return nil
}

func (n *Notes) spousesAreOnBothNotes() error {
	spouses := map[string][]string{}
	for name, person := range n.People {
		spouses[name] = person.Spouse
	}

	return areOnBothNotes("spouse", spouses)
}

func (n *Notes) siblingsAreOnBothNotes() error {
	siblings := map[string][]string{}
	for name, person := range n.People {
		siblings[name] = person.Sibling
	}

	return areOnBothNotes("sibling", siblings)
}

func (n *Notes) samePlacesAreOnBothNotes() error {
	places := map[string][]string{}
	for name, place := range n.Places {
		places[name] = place.SaidToBeTheSameAs
	}

	return areOnBothNotes("said_to_be_the_same_as", places)
}

// areOnBothNotes takes each note's links, and allows a link to a note that does not exist yet.
func areOnBothNotes(property string, links map[string][]string) error {
	for _, name := range slices.Sorted(maps.Keys(links)) {
		for _, link := range links[name] {
			other := linkName(link)

			back, ok := links[other]
			if ok && !slices.ContainsFunc(back, func(l string) bool { return linkName(l) == name }) {
				return fmt.Errorf("%s: %w: %s %q", name, errOneSided, property, other)
			}
		}
	}

	return nil
}

// borderPlacesHaveNotes checks a border's region too.
func (n *Notes) borderPlacesHaveNotes() error {
	for _, name := range slices.Sorted(maps.Keys(n.Borders)) {
		border := n.Borders[name]

		for _, link := range append([]string{border.BorderOf}, border.BorderPlaces...) {
			if _, ok := n.Place(link); !ok {
				return fmt.Errorf("%s: %w: %q", name, errNoPlace, linkName(link))
			}
		}
	}

	return nil
}

// borderStylesDiffer allows borders of different regions to share a style.
func (n *Notes) borderStylesDiffer() error {
	type line struct {
		region string
		style  int
	}

	used := map[line]string{}

	for _, name := range slices.Sorted(maps.Keys(n.Borders)) {
		border := n.Borders[name]
		drawn := line{linkName(border.BorderOf), border.Style}

		if other, ok := used[drawn]; ok {
			return fmt.Errorf("%s: %w: %d, by %q", name, errStyle, border.Style, other)
		}

		used[drawn] = name
	}

	return nil
}
