package notes

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/model"
)

var (
	errVerseLink = errors.New("link to a verse that does not exist")
	errFollows   = errors.New("dated before what it follows")
	errWrongType = errors.New("link to the wrong type of note")
	errLoop      = errors.New("is their own ancestor")
	errOneSided  = errors.New("missing on the other note")
	errNoPlace   = errors.New("border place has no note")
	errStyle     = errors.New("style is already used")
)

// Check returns the first rule that the notes break between them.
func (n *Notes) Check() error {
	rules := []func() error{
		n.verseLinksAreReal,
		n.eventsFollowInOrder,
		n.periodsFollowInOrder,
		n.familyLinksAreToPeople,
		n.placeLinksAreToPlaces,
		n.groupLinksAreToGroups,
		n.eventLinksAreToTheirType,
		n.periodLinksAreToTheirType,
		n.noOneIsTheirOwnAncestor,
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
			if _, err := bible.ParseChapter(link.Note); !ok && err == nil {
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
		links[name] = event.Verses
	}

	for name, border := range n.Borders {
		links[name] = border.Verses
	}

	return links
}

// eventsFollowInOrder allows an event, or the one it follows, to have no date.
func (n *Notes) eventsFollowInOrder() error {
	for _, name := range slices.Sorted(maps.Keys(n.Events)) {
		event := n.Events[name]
		before := n.Events[event.Follows.Note]

		if err := followsInOrder(name, event.Year(), event.Follows, before.Year()); err != nil {
			return err
		}
	}

	return nil
}

// periodsFollowInOrder allows a period, or the one it follows, to have no date.
func (n *Notes) periodsFollowInOrder() error {
	for _, name := range slices.Sorted(maps.Keys(n.Periods)) {
		period := n.Periods[name]
		before := n.Periods[period.Follows.Note]

		if err := followsInOrder(name, period.Year(), period.Follows, before.Year()); err != nil {
			return err
		}
	}

	return nil
}

func followsInOrder(name string, year model.Year, follows model.Link, before model.Year) error {
	if year != 0 && before != 0 && year < before {
		return fmt.Errorf("%s: %w: %d, but %q is %d", name, errFollows, year, follows.Note, before)
	}

	return nil
}

func (n *Notes) familyLinksAreToPeople() error {
	isPerson := func(link model.Link) bool {
		_, ok := n.Person(link)

		return ok
	}

	for _, name := range slices.Sorted(maps.Keys(n.People)) {
		person := n.People[name]

		err := n.areToType(name, isPerson,
			property{"father", []model.Link{person.Father}},
			property{"mother", []model.Link{person.Mother}},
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
	isPlace := func(link model.Link) bool {
		_, ok := n.Place(link)

		return ok
	}

	for _, name := range slices.Sorted(maps.Keys(n.People)) {
		person := n.People[name]

		err := n.areToType(name, isPlace,
			property{"place_of_birth", []model.Link{person.PlaceOfBirth}},
			property{"place_of_death", []model.Link{person.PlaceOfDeath}},
		)
		if err != nil {
			return err
		}
	}

	for _, name := range slices.Sorted(maps.Keys(n.Places)) {
		place := n.Places[name]

		err := n.areToType(name, isPlace,
			property{"located_in", []model.Link{place.LocatedIn}},
			property{"said_to_be_the_same_as", place.SaidToBeTheSameAs},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func (n *Notes) groupLinksAreToGroups() error {
	for _, name := range slices.Sorted(maps.Keys(n.People)) {
		if err := n.areToType(name, n.isGroup, property{"member_of", n.People[name].MemberOf}); err != nil {
			return err
		}
	}

	for _, name := range slices.Sorted(maps.Keys(n.Groups)) {
		if err := n.areToType(name, n.isGroup, property{"part_of", []model.Link{n.Groups[name].PartOf}}); err != nil {
			return err
		}
	}

	return nil
}

func (n *Notes) eventLinksAreToTheirType() error {
	isEvent := func(link model.Link) bool {
		_, ok := n.Event(link)

		return ok
	}

	isPlace := func(link model.Link) bool {
		_, ok := n.Place(link)

		return ok
	}

	for _, name := range slices.Sorted(maps.Keys(n.Events)) {
		event := n.Events[name]

		errs := []error{
			n.areToType(name, isEvent,
				property{"part_of", []model.Link{event.PartOf}},
				property{"follows", []model.Link{event.Follows}},
			),
			n.areToType(name, n.isPersonOrGroup, property{"participant", event.Participant}),
			n.areToType(name, isPlace, property{"location", event.Location}),
			n.areToType(name, n.isPeriod, property{"time_period", []model.Link{event.TimePeriod}}),
		}
		for _, err := range errs {
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (n *Notes) periodLinksAreToTheirType() error {
	for _, name := range slices.Sorted(maps.Keys(n.Periods)) {
		period := n.Periods[name]

		errs := []error{
			n.areToType(name, n.isPersonOrGroup, property{"participant", period.Participant}),
			n.areToType(name, n.isPeriod, property{"follows", []model.Link{period.Follows}}),
		}
		for _, err := range errs {
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (n *Notes) isGroup(link model.Link) bool {
	_, ok := n.Group(link)

	return ok
}

func (n *Notes) isPeriod(link model.Link) bool {
	_, ok := n.Period(link)

	return ok
}

func (n *Notes) isPersonOrGroup(link model.Link) bool {
	_, person := n.Person(link)

	return person || n.isGroup(link)
}

type property struct {
	name  string
	links []model.Link
}

// areToType allows a link to a note that does not exist yet.
func (n *Notes) areToType(note string, isType func(link model.Link) bool, properties ...property) error {
	for _, p := range properties {
		for _, link := range p.links {
			if n.exists(link) && !isType(link) {
				return fmt.Errorf("%s: %w: %s %q", note, errWrongType, p.name, link.Note)
			}
		}
	}

	return nil
}

func (n *Notes) noOneIsTheirOwnAncestor() error {
	for _, name := range slices.Sorted(maps.Keys(n.People)) {
		if slices.Contains(n.ancestors(name), name) {
			return fmt.Errorf("%s: %w", name, errLoop)
		}
	}

	return nil
}

// ancestors returns everyone above a person, through fathers and mothers, each
// once. In a loop, that includes the person.
func (n *Notes) ancestors(person string) []string {
	var found []string

	next := []string{person}
	for len(next) > 0 {
		child := n.People[next[0]]
		next = next[1:]

		for _, parent := range []string{child.Father.Note, child.Mother.Note} {
			if parent != "" && !slices.Contains(found, parent) {
				found = append(found, parent)
				next = append(next, parent)
			}
		}
	}

	return found
}

func (n *Notes) spousesAreOnBothNotes() error {
	spouses := map[string][]model.Link{}
	for name, person := range n.People {
		spouses[name] = person.Spouse
	}

	return areOnBothNotes("spouse", spouses)
}

func (n *Notes) siblingsAreOnBothNotes() error {
	siblings := map[string][]model.Link{}
	for name, person := range n.People {
		siblings[name] = person.Sibling
	}

	return areOnBothNotes("sibling", siblings)
}

func (n *Notes) samePlacesAreOnBothNotes() error {
	places := map[string][]model.Link{}
	for name, place := range n.Places {
		places[name] = place.SaidToBeTheSameAs
	}

	return areOnBothNotes("said_to_be_the_same_as", places)
}

// areOnBothNotes takes each note's links, and allows a link to a note that does not exist yet.
func areOnBothNotes(property string, links map[string][]model.Link) error {
	for _, name := range slices.Sorted(maps.Keys(links)) {
		for _, link := range links[name] {
			other := link.Note

			back, ok := links[other]
			if ok && !slices.ContainsFunc(back, func(l model.Link) bool { return l.Note == name }) {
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

		for _, link := range append([]model.Link{border.BorderOf}, border.BorderPlaces...) {
			if _, ok := n.Place(link); !ok {
				return fmt.Errorf("%s: %w: %q", name, errNoPlace, link.Note)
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
		drawn := line{border.BorderOf.Note, border.Style}

		if other, ok := used[drawn]; ok {
			return fmt.Errorf("%s: %w: %d, by %q", name, errStyle, border.Style, other)
		}

		used[drawn] = name
	}

	return nil
}
