package notes

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/model"
)

var (
	errVerseLink = errors.New("link to a verse that does not exist")
	errVerseText = errors.New("link text does not start with its verse")
	errBackwards = errors.New("verse range runs backwards")
	errFollows   = errors.New("dated before what it follows")
	errWrongType = errors.New("link to the wrong type of note")
	errLoop      = errors.New("is their own ancestor")
	errPartLoop  = errors.New("is part of itself")
	errOneSided  = errors.New("missing on the other note")
	errNoPlace   = errors.New("border place has no note")
	errStyle     = errors.New("style is already used")
	errSameIDs   = errors.New("has the same IDs as")
)

// Check returns the first rule that the notes break between them.
func (n *Notes) Check() error {
	rules := []func() error{
		n.idsDiffer,
		n.verseLinksAreReal,
		n.verseLinksShowTheirVerse,
		n.eventsFollowInOrder,
		n.periodsFollowInOrder,
		n.familyLinksAreToPeople,
		n.placeLinksAreToPlaces,
		n.groupLinksAreToGroups,
		n.eventLinksAreToEvents,
		n.periodLinksAreToPeriods,
		n.participantsArePeopleOrGroups,
		n.noOneIsTheirOwnAncestor,
		n.noEventIsPartOfItself,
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

// verseLinksAreReal allows a link to a chapter that has no note yet, and a range that
// ends in another book.
func (n *Notes) verseLinksAreReal() error {
	links := n.verseLinks()

	for name, noteLinks := range links {
		for _, link := range withRangeEnds(noteLinks) {
			first, last := link.Verses()
			if last < first {
				return fmt.Errorf("%s: %w: %q", name, errBackwards, link.Text)
			}

			chapter, ok := n.Chapters[link.Note]
			if _, err := bible.ParseChapter(link.Note); !ok && err == nil {
				continue
			}

			if !slices.ContainsFunc(chapter.Text.Verses, func(v model.Verse) bool { return v.ID == link.Verse }) {
				return fmt.Errorf("%s: %w: %q", name, errVerseLink, link.Note+"#^"+link.Verse)
			}

			if last > len(chapter.Text.Verses) {
				return fmt.Errorf("%s: %w: %q", name, errVerseLink, link.Text)
			}
		}
	}

	return nil
}

// chapterEnd finds "–12:3" in "Genesis 11:31–12:3".
var chapterEnd = regexp.MustCompile(`–(\d+):(\d+)$`)

// withRangeEnds adds a link to 12:3 for "Genesis 11:31–12:3", which links to 11:31.
func withRangeEnds(links []model.Link) []model.Link {
	all := slices.Clone(links)

	for _, link := range links {
		if end := chapterEnd.FindStringSubmatch(link.Text); end != nil {
			book := link.Note[:strings.LastIndex(link.Note, "-")+1]
			all = append(all, model.Link{Note: book + end[1], Verse: "v" + end[2]})
		}
	}

	return all
}

// verseLinksShowTheirVerse allows more after the verse, such as the end of a range.
func (n *Notes) verseLinksShowTheirVerse() error {
	links := n.verseLinks()

	for name, noteLinks := range links {
		for _, link := range noteLinks {
			chapter, _ := bible.ParseChapter(link.Note) // verseLinksAreReal refuses a link to no chapter
			verse := fmt.Sprintf("%s %d:%s", chapter.Book.Name, chapter.Number, strings.TrimPrefix(link.Verse, "v"))

			rest, ok := strings.CutPrefix(link.Text, verse)
			if !ok || startsWithDigit.MatchString(rest) { // "Genesis 11:31" is not verse 3
				return fmt.Errorf("%s: %w: %q, not %q", name, errVerseText, link.Text, verse)
			}
		}
	}

	return nil
}

var startsWithDigit = regexp.MustCompile(`^\d`)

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
	for name, event := range n.Events {
		before := n.Events[event.Follows.Note]

		if err := followsInOrder(name, event.Year(), event.Follows, before.Year()); err != nil {
			return err
		}
	}

	return nil
}

// periodsFollowInOrder allows a period, or the one it follows, to have no date.
func (n *Notes) periodsFollowInOrder() error {
	for name, period := range n.Periods {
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

// familyLinksAreToPeople allows a link to a note that does not exist yet.
func (n *Notes) familyLinksAreToPeople() error {
	for name, person := range n.People {
		family := slices.Concat([]model.Link{person.Father, person.Mother}, person.Spouse, person.Sibling)

		for _, link := range family {
			if _, ok := n.Person(link); !ok && n.exists(link) {
				return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
			}
		}
	}

	return nil
}

// placeLinksAreToPlaces allows a link to a note that does not exist yet.
func (n *Notes) placeLinksAreToPlaces() error {
	for name, person := range n.People {
		for _, link := range []model.Link{person.PlaceOfBirth, person.PlaceOfDeath} {
			if _, ok := n.Place(link); !ok && n.exists(link) {
				return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
			}
		}
	}

	for name, place := range n.Places {
		for _, link := range append([]model.Link{place.LocatedIn}, place.SaidToBeTheSameAs...) {
			if _, ok := n.Place(link); !ok && n.exists(link) {
				return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
			}
		}
	}

	for name, event := range n.Events {
		for _, link := range event.Location {
			if _, ok := n.Place(link); !ok && n.exists(link) {
				return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
			}
		}
	}

	return nil
}

// groupLinksAreToGroups allows a link to a note that does not exist yet.
func (n *Notes) groupLinksAreToGroups() error {
	for name, person := range n.People {
		for _, link := range person.MemberOf {
			if _, ok := n.Group(link); !ok && n.exists(link) {
				return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
			}
		}
	}

	for name, group := range n.Groups {
		link := group.PartOf
		if _, ok := n.Group(link); !ok && n.exists(link) {
			return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
		}
	}

	return nil
}

// eventLinksAreToEvents allows a link to a note that does not exist yet.
func (n *Notes) eventLinksAreToEvents() error {
	for name, event := range n.Events {
		for _, link := range []model.Link{event.PartOf, event.Follows} {
			if _, ok := n.Event(link); !ok && n.exists(link) {
				return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
			}
		}
	}

	return nil
}

// periodLinksAreToPeriods allows a link to a note that does not exist yet.
func (n *Notes) periodLinksAreToPeriods() error {
	for name, event := range n.Events {
		link := event.TimePeriod
		if _, ok := n.Period(link); !ok && n.exists(link) {
			return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
		}
	}

	for name, period := range n.Periods {
		link := period.Follows
		if _, ok := n.Period(link); !ok && n.exists(link) {
			return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
		}
	}

	return nil
}

// participantsArePeopleOrGroups allows a link to a note that does not exist yet.
func (n *Notes) participantsArePeopleOrGroups() error {
	for name, event := range n.Events {
		for _, link := range event.Participant {
			_, person := n.Person(link)
			_, group := n.Group(link)

			if !person && !group && n.exists(link) {
				return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
			}
		}
	}

	for name, period := range n.Periods {
		for _, link := range period.Participant {
			_, person := n.Person(link)
			_, group := n.Group(link)

			if !person && !group && n.exists(link) {
				return fmt.Errorf("%s: %w: %q", name, errWrongType, link.Note)
			}
		}
	}

	return nil
}

func (n *Notes) noOneIsTheirOwnAncestor() error {
	parents := func(name string) []model.Link {
		person := n.People[name]

		return []model.Link{person.Father, person.Mother}
	}

	for name := range n.People {
		if isInLoop(name, parents) {
			return fmt.Errorf("%s: %w", name, errLoop)
		}
	}

	return nil
}

func (n *Notes) noEventIsPartOfItself() error {
	bigger := func(name string) []model.Link {
		return []model.Link{n.Events[name].PartOf}
	}

	for name := range n.Events {
		if isInLoop(name, bigger) {
			return fmt.Errorf("%s: %w", name, errPartLoop)
		}
	}

	return nil
}

// isInLoop follows a note's links up, such as to parents, and returns true if
// they lead back to it.
func isInLoop(name string, up func(string) []model.Link) bool {
	seen := map[string]bool{}

	next := up(name)
	for len(next) > 0 {
		link := next[0]
		next = next[1:]

		if link.Note == name {
			return true
		}

		if link.Note != "" && !seen[link.Note] {
			seen[link.Note] = true
			next = append(next, up(link.Note)...)
		}
	}

	return false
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
	for name, noteLinks := range links {
		for _, link := range noteLinks {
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
	for name, border := range n.Borders {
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

	for name, border := range n.Borders {
		drawn := line{border.BorderOf.Note, border.Style}

		if other, ok := used[drawn]; ok {
			return fmt.Errorf("%s: %w: %d, by %q", name, errStyle, border.Style, other)
		}

		used[drawn] = name
	}

	return nil
}

// noteIDs has "" for an ID that the note does not have.
type noteIDs struct {
	kind                         string // "person"
	theographic, tipnr, wikidata string
}

// idsDiffer finds a note left behind after its entry is renamed. It allows notes
// of the same kind to share some of their IDs, and notes of different kinds to share all.
func (n *Notes) idsDiffer() error {
	used := map[noteIDs]string{} // the note's name, by its IDs

	for name, ids := range n.ids() {
		if other, ok := used[ids]; ok {
			return fmt.Errorf("%s: %w %q", name, errSameIDs, other)
		}

		used[ids] = name
	}

	return nil
}

// ids returns each note's IDs. Chapters and borders have none.
func (n *Notes) ids() map[string]noteIDs {
	ids := map[string]noteIDs{}

	for name, person := range n.People {
		ids[name] = noteIDs{"person", strings.Join(person.TheographicID, " "), person.TIPNRID, person.Wikidata}
	}

	for name, place := range n.Places {
		ids[name] = noteIDs{"place", strings.Join(place.TheographicID, " "), place.TIPNRID, place.Wikidata}
	}

	for name, group := range n.Groups {
		ids[name] = noteIDs{"group", strings.Join(group.TheographicID, " "), group.TIPNRID, group.Wikidata}
	}

	for name, event := range n.Events {
		ids[name] = noteIDs{"event", strings.Join(event.TheographicID, " "), "", event.Wikidata}
	}

	for name, period := range n.Periods {
		ids[name] = noteIDs{"period", strings.Join(period.TheographicID, " "), "", period.Wikidata}
	}

	return ids
}
