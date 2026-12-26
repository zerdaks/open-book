// Package legacybrief gathers what the sources say about one chapter.
//
// Gathering is a pure key lookup: the chapter's verse references find its
// verses, the names in them and their cross-references, and the IDs found with
// them find the records of the people, places, groups and events involved.
// Nothing is chosen, so the same sources always give the same brief.
package legacybrief

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/zerdaks/open-book/internal/library"
)

// Brief is what the sources say about one chapter.
type Brief struct {
	// Name is the chapter's readable name, such as "Genesis 12", and Slug its
	// note name, such as "genesis-12".
	Name, Slug string
	Verses     []Verse

	// The records of every entity named in the chapter's verses.
	TIPNR             []library.TIPNREntity
	TheographicPeople []library.TheographicPerson
	TheographicGroups []library.TheographicGroup
	TheographicPlaces []library.TheographicPlace
	TheographicEvents []library.TheographicEvent
	AncientPlaces     []library.AncientPlace
	ModernPlaces      []library.ModernPlace

	// SharedNames holds, by TIPNR unique name, the other entities anywhere in
	// the Bible that TIPNR gives the same name, so that a shared name is
	// qualified on its first import.
	SharedNames map[string][]library.TIPNREntity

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
	CrossReferences []library.CrossReference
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
func ParseChapter(slug string) (library.Book, int, error) {
	i := strings.LastIndexByte(slug, '-')
	if i < 0 {
		return library.Book{}, 0, fmt.Errorf("%w: %q", errChapter, slug)
	}

	chapter, err := strconv.Atoi(slug[i+1:])
	if err != nil || chapter < 1 {
		return library.Book{}, 0, fmt.Errorf("%w: %q", errChapter, slug)
	}

	for _, b := range library.Books {
		if b.Slug() == slug[:i] {
			return b, chapter, nil
		}
	}

	return library.Book{}, 0, fmt.Errorf("%w: unknown book in %q", errChapter, slug)
}

var (
	errNoVerses = errors.New("no verses in the Berean Standard Bible")
	errNotInBSB = errors.New("not a verse of the Berean Standard Bible; list it in internal/library/inconsistencies.yaml")
)

// Gather collects what lib says about one chapter of book.
func Gather(lib *library.Library, book library.Book, chapter int) (Brief, error) {
	b := Brief{
		Name:   fmt.Sprintf("%s %d", book.Name(), chapter),
		Slug:   fmt.Sprintf("%s-%d", book.Slug(), chapter),
		labels: map[string]string{},
	}

	inChapter := func(r library.Ref) bool { return r.Book == book.OSIS && r.Chapter == chapter }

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

	if err := unplaced(lib, inChapter, byNumber); err != nil {
		return Brief{}, fmt.Errorf("%s: %w", b.Name, err)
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
		slices.SortStableFunc(b.Verses[i].CrossReferences, func(x, y library.CrossReference) int {
			return cmp.Compare(y.Votes, x.Votes)
		})
	}

	return b, nil
}

// unplaced reports references to verses the Berean Standard Bible lacks: in
// the chapter, and cross-reference targets in chapters it has.
func unplaced(lib *library.Library, inChapter func(library.Ref) bool, verses map[int]*Verse) error {
	missing := map[string]bool{}

	check := func(source string, r library.Ref) {
		if inChapter(r) && verses[r.Verse] == nil {
			missing[source+": "+r.String()] = true
		}
	}

	for _, e := range lib.TIPNR {
		for _, form := range e.Forms {
			for _, m := range form.Mentions {
				check("TIPNR", m.Ref)
			}
		}
	}

	for _, v := range lib.TheographicVerses {
		if r, err := library.ParseOSIS(v.OSIS); err == nil {
			check("Theographic", r)
		}
	}

	for _, p := range lib.AncientPlaces {
		for _, osis := range p.Verses {
			if r, err := library.ParseOSIS(osis); err == nil {
				check("OpenBible.info geocoding", r)
			}
		}
	}

	type chapter struct {
		book   string
		number int
	}

	have, chapters := map[library.Ref]bool{}, map[chapter]bool{}
	for _, v := range lib.Verses {
		have[v.Ref] = true
		chapters[chapter{v.Ref.Book, v.Ref.Chapter}] = true
	}

	for _, c := range lib.CrossReferences {
		if !inChapter(c.From) {
			continue
		}

		check("cross-references", c.From)

		for _, r := range []library.Ref{c.To, c.ToEnd} {
			if r != (library.Ref{}) && !have[r] && chapters[chapter{r.Book, r.Chapter}] {
				missing["cross-references: "+r.String()] = true
			}
		}
	}

	if len(missing) == 0 {
		return nil
	}

	return fmt.Errorf("%s: %w", strings.Join(slices.Sorted(maps.Keys(missing)), ", "), errNotInBSB)
}

// gatherTIPNR records each name TIPNR lists in the chapter, and the entities
// they belong to.
func gatherTIPNR(b *Brief, lib *library.Library, inChapter func(library.Ref) bool, verses map[int]*Verse) {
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

	names := library.IndexTIPNRNames(lib.TIPNR)

	for _, e := range b.TIPNR {
		if others := names.Others(library.UnifiedName(e.ID), e.ID); len(others) > 0 {
			if b.SharedNames == nil {
				b.SharedNames = map[string][]library.TIPNREntity{}
			}

			b.SharedNames[e.ID] = others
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
func gatherTheographic(b *Brief, lib *library.Library, inChapter func(library.Ref) bool, verses map[int]*Verse) {
	people, places, events := set{}, set{}, set{}

	for _, tv := range lib.TheographicVerses {
		b.labels[tv.ID] = tv.OSIS

		ref, err := library.ParseOSIS(tv.OSIS)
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
func gatherGeocoding(b *Brief, lib *library.Library, inChapter func(library.Ref) bool, verses map[int]*Verse) {
	sites := set{}

	for _, place := range lib.AncientPlaces {
		found := false

		for _, osis := range place.Verses {
			ref, err := library.ParseOSIS(osis)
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
