// Package brief gathers what the sources say about one chapter.
//
// Gathering is a pure key lookup: the chapter's verse references find its
// verses, the names in them and their cross-references, and the IDs found with
// them find the records of the people, places, groups and events involved.
// Nothing is chosen, so the same sources always give the same brief.
package brief

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zerdaks/open-book/internal/sources"
)

// Brief is what the sources say about one chapter.
type Brief struct {
	// Name is the chapter's readable name, such as "Genesis 12", and Slug its
	// note name, such as "genesis-12".
	Name, Slug string
	Verses     []Verse

	// The records of every entity named in the chapter's verses.
	TIPNR             []sources.TIPNREntity
	TheographicPeople []sources.TheographicPerson
	TheographicGroups []sources.TheographicGroup
	TheographicPlaces []sources.TheographicPlace
	TheographicEvents []sources.TheographicEvent
	AncientPlaces     []sources.AncientPlace
	ModernPlaces      []sources.ModernPlace

	// labels names Theographic records by their lookup or title, and verses
	// by their reference, so the rendered brief can show more than record ids.
	labels map[string]string
}

// Verse is one verse with everything the sources record in it.
type Verse struct {
	Number int
	// Text is the Berean Standard Bible's text.
	Text string
	// Names lists the names TIPNR records in the verse, sorted by form and
	// occurrence.
	Names []Name
	// TheographicPeople, TheographicPlaces and TheographicEvents hold the ids
	// of the Theographic records for the verse.
	TheographicPeople, TheographicPlaces, TheographicEvents []string
	// AncientPlaces holds the ids of the OpenBible.info places it names.
	AncientPlaces []string
	// CrossReferences lists the verses it points to, most votes first.
	CrossReferences []sources.CrossReference
}

// Name is one use of a name that TIPNR records in a verse.
type Name struct {
	// Form is the name as TIPNR writes it, which follows the ESV, such as
	// "Abram" or "Negeb".
	Form string
	// Occurrence says which use of the form in the verse is meant: 1 for the
	// first, 2 for the second, or 0 when TIPNR records one.
	Occurrence int
	// ID is the TIPNR entity's unique name, such as "Abraham@Gen.11.26-1Pe".
	ID string
}

var errChapter = errors.New("not a chapter")

// ParseChapter reads a chapter note's name, such as "genesis-12" or
// "1-samuel-17", into its book and chapter number.
func ParseChapter(slug string) (sources.Book, int, error) {
	i := strings.LastIndexByte(slug, '-')
	if i < 0 {
		return sources.Book{}, 0, fmt.Errorf("%w: %q", errChapter, slug)
	}

	chapter, err := strconv.Atoi(slug[i+1:])
	if err != nil || chapter < 1 {
		return sources.Book{}, 0, fmt.Errorf("%w: %q", errChapter, slug)
	}

	for _, b := range sources.Books {
		if bookSlug(b) == slug[:i] {
			return b, chapter, nil
		}
	}

	return sources.Book{}, 0, fmt.Errorf("%w: unknown book in %q", errChapter, slug)
}

// bookName returns the book's readable name in the vault: the Berean Standard
// Bible's, except that the conventions call the Song of Solomon the Song of
// Songs.
func bookName(b sources.Book) string {
	if b.OSIS == "Song" {
		return "Song of Songs"
	}

	return b.BSB
}

// bookSlug returns the slug of the book's readable name, such as "1-samuel".
func bookSlug(b sources.Book) string {
	return strings.ReplaceAll(strings.ToLower(bookName(b)), " ", "-")
}

var errNoVerses = errors.New("no verses in the Berean Standard Bible")

// Gather collects what lib says about one chapter of book.
func Gather(lib *sources.Library, book sources.Book, chapter int) (Brief, error) {
	b := Brief{
		Name:   fmt.Sprintf("%s %d", bookName(book), chapter),
		Slug:   fmt.Sprintf("%s-%d", bookSlug(book), chapter),
		labels: map[string]string{},
	}

	inChapter := func(r sources.Ref) bool { return r.Book == book.OSIS && r.Chapter == chapter }

	byNumber := map[int]*Verse{}

	for _, v := range lib.Verses {
		if inChapter(v.Ref) {
			b.Verses = append(b.Verses, Verse{Number: v.Ref.Verse, Text: v.Text})
		}
	}

	if len(b.Verses) == 0 {
		return Brief{}, fmt.Errorf("%s: %w", b.Name, errNoVerses)
	}

	for i := range b.Verses {
		byNumber[b.Verses[i].Number] = &b.Verses[i]
	}

	gatherTIPNR(&b, lib, inChapter, byNumber)
	gatherTheographic(&b, lib, inChapter, byNumber)
	gatherGeocoding(&b, lib, inChapter, byNumber)

	for _, c := range lib.CrossReferences {
		if v := byNumber[c.From.Verse]; v != nil && inChapter(c.From) {
			v.CrossReferences = append(v.CrossReferences, c)
		}
	}

	for i := range b.Verses {
		slices.SortStableFunc(b.Verses[i].CrossReferences, func(x, y sources.CrossReference) int {
			return cmp.Compare(y.Votes, x.Votes)
		})
	}

	return b, nil
}

// gatherTIPNR records each name TIPNR lists in the chapter, and the entities
// they belong to.
func gatherTIPNR(b *Brief, lib *sources.Library, inChapter func(sources.Ref) bool, verses map[int]*Verse) {
	for _, e := range lib.TIPNR {
		named := false

		for _, form := range e.Forms {
			for _, m := range form.Mentions {
				if v := verses[m.Ref.Verse]; v != nil && inChapter(m.Ref) {
					v.Names = append(v.Names, Name{Form: form.Name, Occurrence: m.Occurrence, ID: e.ID})
					named = true
				}
			}
		}

		if named {
			b.TIPNR = append(b.TIPNR, e)
		}
	}

	for i := range b.Verses {
		slices.SortStableFunc(b.Verses[i].Names, func(x, y Name) int {
			return cmp.Or(cmp.Compare(x.Form, y.Form), cmp.Compare(x.Occurrence, y.Occurrence), cmp.Compare(x.ID, y.ID))
		})
	}
}

// gatherTheographic records the Theographic people, places and events of each
// verse, then their records and the groups the people belong to.
func gatherTheographic(b *Brief, lib *sources.Library, inChapter func(sources.Ref) bool, verses map[int]*Verse) {
	people, places, events := set{}, set{}, set{}

	for _, tv := range lib.TheographicVerses {
		b.labels[tv.ID] = tv.OSIS

		ref, err := sources.ParseOSIS(tv.OSIS)
		if err != nil || !inChapter(ref) {
			continue
		}

		if v := verses[ref.Verse]; v != nil {
			v.TheographicPeople = tv.People
			v.TheographicPlaces = tv.Places
			v.TheographicEvents = tv.Events
			people.add(tv.People...)
			places.add(tv.Places...)
			events.add(tv.Events...)
		}
	}

	groups := set{}

	for _, p := range lib.TheographicPeople {
		b.labels[p.ID] = p.Lookup

		if people[p.ID] {
			b.TheographicPeople = append(b.TheographicPeople, p)
			groups.add(p.MemberOf...)
		}
	}

	for _, p := range lib.TheographicPlaces {
		b.labels[p.ID] = p.Lookup

		if places[p.ID] {
			b.TheographicPlaces = append(b.TheographicPlaces, p)
		}
	}

	for _, e := range lib.TheographicEvents {
		b.labels[e.ID] = e.Title

		if events[e.ID] {
			b.TheographicEvents = append(b.TheographicEvents, e)
		}
	}

	for _, g := range lib.TheographicGroups {
		b.labels[g.ID] = g.Name

		if groups[g.ID] {
			b.TheographicGroups = append(b.TheographicGroups, g)
		}
	}
}

// gatherGeocoding records the OpenBible.info places that list a verse of the
// chapter, and the modern sites proposed for them.
func gatherGeocoding(b *Brief, lib *sources.Library, inChapter func(sources.Ref) bool, verses map[int]*Verse) {
	sites := set{}

	for _, place := range lib.AncientPlaces {
		found := false

		for _, osis := range place.Verses {
			ref, err := sources.ParseOSIS(osis)
			if err != nil || !inChapter(ref) {
				continue
			}

			if v := verses[ref.Verse]; v != nil && !slices.Contains(v.AncientPlaces, place.ID) {
				v.AncientPlaces = append(v.AncientPlaces, place.ID)
				found = true
			}
		}

		if found {
			b.AncientPlaces = append(b.AncientPlaces, place)

			for _, i := range place.Identifications {
				if i.Source == "modern" {
					sites.add(i.ID)
				}
			}
		}
	}

	for _, m := range lib.ModernPlaces {
		if sites[m.ID] {
			b.ModernPlaces = append(b.ModernPlaces, m)
		}
	}
}

// set is a set of ids.
type set map[string]bool

func (s set) add(ids ...string) {
	for _, id := range ids {
		s[id] = true
	}
}
