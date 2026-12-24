package decisions

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/decision"
)

var (
	errSharedID    = errors.New("ID is already used")
	errUnqualified = errors.New("name needs a qualifier")
	errNoEntry     = errors.New("no entry for the name")
	errNoPlace     = errors.New("no place with the name")
	errSkipped     = errors.New("ID is skipped everywhere")
	errOneSided    = errors.New("not chosen back")
)

// Check returns the first rule that the entries break between them.
func (d *Decisions) Check() error {
	rules := []func() error{
		d.idsDiffer,
		d.sharedNamesAreQualified,
		d.linkedNamesHaveEntries,
		d.samePlacesHaveEntries,
		d.entriesAreNotSkipped,
		d.familyChoicesAgree,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// idsDiffer allows entries of different types to share an ID, as a group can have the
// tipnr_id of its land.
func (d *Decisions) idsDiffer() error {
	ids := d.ids()

	for _, kind := range slices.Sorted(maps.Keys(ids)) {
		used := map[string]string{} // the entry's name, by ID

		for _, name := range slices.Sorted(maps.Keys(ids[kind])) {
			for _, id := range ids[kind][name] {
				if other, ok := used[id]; ok {
					return fmt.Errorf("%s: %w: %s, by %q", name, errSharedID, id, other)
				}

				used[id] = name
			}
		}
	}

	return nil
}

// ids returns the IDs of each entry, by type then name. Events and periods are one
// type, since both come from Theographic's events.
func (d *Decisions) ids() map[string]map[string][]string {
	people, places, groups, events := map[string][]string{}, map[string][]string{}, map[string][]string{}, map[string][]string{}

	for name, person := range d.People {
		people[name] = given(person.TheographicID, person.TIPNRID, person.Wikidata)
	}

	for name, place := range d.Places {
		places[name] = given(place.TheographicID, place.TIPNRID, place.OpenBible, place.Wikidata)
	}

	for name, group := range d.Groups {
		groups[name] = given(group.TheographicID, group.TIPNRID, group.Wikidata)
	}

	for name, event := range d.Events {
		events[name] = given(event.TheographicID, event.Wikidata)
	}

	for name, period := range d.Periods {
		events[name] = given(period.TheographicID, period.Wikidata)
	}

	return map[string]map[string][]string{"people": people, "places": places, "groups": groups, "events": events}
}

// given returns the IDs that are not empty.
func given(theographic decision.OneOrMore, others ...string) []string {
	ids := slices.Clone([]string(theographic))

	for _, id := range others {
		if id != "" {
			ids = append(ids, id)
		}
	}

	return ids
}

// sharedNamesAreQualified refuses a plain "Haran" beside "Haran (city)", whatever
// their types.
func (d *Decisions) sharedNamesAreQualified() error {
	qualified := map[string]string{} // "Haran (city)", by "haran"

	for _, name := range d.names() {
		if plain, _, ok := strings.Cut(name, " ("); ok {
			qualified[newFileName(plain)] = name
		}
	}

	for _, name := range d.names() {
		if other, ok := qualified[newFileName(name)]; ok {
			return fmt.Errorf("%s: %w, beside %q", name, errUnqualified, other)
		}
	}

	return nil
}

// linkedNamesHaveEntries allows a link to ~, which has no name.
func (d *Decisions) linkedNamesHaveEntries() error {
	entries := map[string]bool{}
	for _, name := range d.names() {
		entries[name] = true
	}

	for _, chapter := range slices.Sorted(maps.Keys(d.Links)) {
		verses := d.Links[chapter]

		for _, verse := range slices.Sorted(maps.Keys(verses)) {
			for _, link := range verses[verse] {
				if link.Name != "" && !entries[link.Name] {
					return fmt.Errorf("%s: verse %d: %w: %q", chapter, verse, errNoEntry, link.Name)
				}
			}
		}
	}

	return nil
}

func (d *Decisions) samePlacesHaveEntries() error {
	for _, name := range slices.Sorted(maps.Keys(d.Places)) {
		for _, other := range d.Places[name].SaidToBeTheSameAs {
			if _, ok := d.Places[other]; !ok {
				return fmt.Errorf("%s: said_to_be_the_same_as: %w: %q", name, errNoPlace, other)
			}
		}
	}

	return nil
}

// entriesAreNotSkipped allows an entry's ID to be skipped in some verses.
func (d *Decisions) entriesAreNotSkipped() error {
	skipped := map[string]string{} // the chapter that skips it, by ID

	for _, chapter := range slices.Sorted(maps.Keys(d.Skips)) {
		for id, skip := range d.Skips[chapter] {
			if skip.Everywhere {
				skipped[id] = chapter
			}
		}
	}

	ids := d.ids()

	for _, kind := range slices.Sorted(maps.Keys(ids)) {
		for _, name := range slices.Sorted(maps.Keys(ids[kind])) {
			for _, id := range ids[kind][name] {
				if chapter, ok := skipped[id]; ok {
					return fmt.Errorf("%s: %w: %s, in %s", name, errSkipped, id, chapter)
				}
			}
		}
	}

	return nil
}

func (d *Decisions) familyChoicesAgree() error {
	spouses, siblings := map[string][]string{}, map[string][]string{}

	for name, person := range d.People {
		spouses[name] = person.Choose.Spouse
		siblings[name] = person.Choose.Sibling
	}

	if err := choicesAgree("spouse", spouses); err != nil {
		return err
	}

	return choicesAgree("sibling", siblings)
}

// choicesAgree takes each person's choice, and allows the other person to have no
// choice, which is nil, or no entry. An empty choice leaves everyone out.
func choicesAgree(property string, choices map[string][]string) error {
	for _, name := range slices.Sorted(maps.Keys(choices)) {
		for _, other := range choices[name] {
			back := choices[other]
			if back == nil {
				continue
			}

			chosen := false
			for _, person := range back {
				chosen = chosen || person == name
			}

			if !chosen {
				return fmt.Errorf("%s: %s: %w by %q", name, property, errOneSided, other)
			}
		}
	}

	return nil
}
