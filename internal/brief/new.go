package brief

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
	"github.com/zerdaks/open-book/internal/source"
	"github.com/zerdaks/open-book/internal/sources"
)

// New gathers what the sources say about a chapter.
func New(all *sources.Sources, chapter bible.Chapter) Brief {
	verses := newVerses(all, chapter)
	theographic := newTheographic(all, verses)

	return Brief{
		Chapter:     fmt.Sprintf("%s %d", chapter.Book.Name, chapter.Number),
		Verses:      verses,
		Theographic: theographic,
		TIPNR:       newTIPNREntries(all, verses),
		OpenBible:   newOpenBible(all, verses),
		Names:       newNames(all, theographic),
	}
}

func newVerses(all *sources.Sources, chapter bible.Chapter) []Verse {
	tipnr, theographic, ancientPlaces := tipnrNames(all), theographicVerses(all), ancientPlaceIDs(all)

	var verses []Verse

	for _, verse := range all.BibleText {
		if verse.Chapter != chapter {
			continue
		}

		id := osisRef(verse)
		named := theographic[id]

		verses = append(verses, Verse{
			Number:        verse.Number,
			Text:          verse.Text,
			Names:         Names{TIPNR: tipnr[id], Theographic: slices.Concat(named.People, named.Groups)},
			Places:        Places{Theographic: named.Places, OpenBible: ancientPlaces[id]},
			Events:        named.Events,
			RelatedVerses: all.CrossReferences[id],
		})
	}

	return verses
}

// tipnrNames returns the names that TIPNR gives for each verse, such as "Gen.11.26".
func tipnrNames(all *sources.Sources) map[string][]TIPNRName {
	names := map[string][]TIPNRName{}

	for _, id := range slices.Sorted(maps.Keys(all.TIPNR)) {
		for _, form := range all.TIPNR[id].Forms {
			for _, tipnrVerse := range form.Verses {
				verse, occurrence := sources.TIPNRVerse(tipnrVerse)
				names[verse] = append(names[verse], TIPNRName{ID: id, Names: form.Names, Occurrence: occurrence})
			}
		}
	}

	return names
}

// theographicVerses returns what Theographic gives for each verse, such as "Gen.11.26".
func theographicVerses(all *sources.Sources) map[string]source.TheographicVerseFields {
	verses := make(map[string]source.TheographicVerseFields, len(all.TheographicVerses))

	for _, verse := range all.TheographicVerses {
		verses[verse.Fields.OSISRef] = verse.Fields
	}

	return verses
}

// ancientPlaceIDs returns the ancient places in each verse, such as "Gen.11.31".
func ancientPlaceIDs(all *sources.Sources) map[string][]string {
	ids := map[string][]string{}

	for _, id := range slices.Sorted(maps.Keys(all.AncientPlaces)) {
		for _, verse := range all.AncientPlaces[id].Verses {
			ids[verse.OSIS] = append(ids[verse.OSIS], id)
		}
	}

	return ids
}

// newTheographic adds the places that have a named place in their other names, such as Babylon
// for Babel, the groups that the people are members of, and the events that the events are
// part of.
func newTheographic(all *sources.Sources, verses []Verse) Theographic {
	people, places := map[string]source.TheographicPerson{}, map[string]source.TheographicPlace{}
	groups, events := map[string]source.TheographicGroup{}, map[string]source.TheographicEvent{}

	for _, verse := range verses {
		for _, id := range verse.Names.Theographic {
			if person, ok := all.TheographicPeople[id]; ok {
				people[id] = person
			} else {
				groups[id] = all.TheographicGroups[id]
			}
		}

		for _, id := range verse.Places.Theographic {
			places[id] = all.TheographicPlaces[id]
		}

		for _, id := range verse.Events {
			addEvent(events, all, id)
		}
	}

	named := maps.Clone(places)

	for id, place := range all.TheographicPlaces {
		for _, other := range place.Fields.OtherNames {
			if _, ok := named[other]; ok {
				places[id] = place
			}
		}
	}

	for _, person := range people {
		for _, id := range person.Fields.MemberOf {
			groups[id] = all.TheographicGroups[id]
		}
	}

	return Theographic{People: people, Places: places, Groups: groups, Events: events}
}

// addEvent adds an event, such as Abraham's birth, the event it is part of, such as his
// lifetime, and so on.
func addEvent(events map[string]source.TheographicEvent, all *sources.Sources, id string) {
	if _, added := events[id]; added {
		return
	}

	event := all.TheographicEvents[id]
	event.Fields.Verses = verseLinks(all, event.Fields.Verses)
	events[id] = event

	for _, parent := range event.Fields.PartOf {
		addEvent(events, all, parent)
	}
}

// verseLinks returns one link for verses that follow each other in a chapter.
func verseLinks(all *sources.Sources, ids []string) []string {
	ranges := verseRanges(all, ids)

	links := make([]string, 0, len(ranges))
	for _, verses := range ranges {
		links = append(links, verseLink(verses))
	}

	return links
}

// verseRanges returns the verses in the Bible's order, split where one doesn't follow the last.
func verseRanges(all *sources.Sources, ids []string) [][]source.Verse {
	linked := map[string]bool{}
	for _, id := range ids {
		linked[all.TheographicVerses[id].Fields.OSISRef] = true
	}

	var ranges [][]source.Verse

	previous := -1 // no verse yet

	for i, verse := range all.BibleText {
		if !linked[osisRef(verse)] {
			continue
		}

		if previous >= 0 && previous == i-1 && all.BibleText[previous].Chapter == verse.Chapter {
			ranges[len(ranges)-1] = append(ranges[len(ranges)-1], verse)
		} else {
			ranges = append(ranges, []source.Verse{verse})
		}

		previous = i
	}

	return ranges
}

// verseLink returns "[[genesis-11#^v26|Genesis 11:26–27]]".
func verseLink(together []source.Verse) string {
	first, last := together[0], together[len(together)-1]
	chapter := first.Chapter

	text := fmt.Sprintf("%s %d:%s", chapter.Book.Name, chapter.Number, first.Number)
	if last.Number != first.Number {
		text += "–" + last.Number
	}

	return fmt.Sprintf("[[%s#^v%s|%s]]", chapter, first.Number, text)
}

// osisRef returns "Gen.11.26".
func osisRef(verse source.Verse) string {
	return fmt.Sprintf("%s.%d.%s", verse.Chapter.Book.Code, verse.Chapter.Number, verse.Number)
}

// newTIPNREntries gives each entry the others with the same name.
func newTIPNREntries(all *sources.Sources, verses []Verse) map[string]TIPNREntry {
	entries := map[string]TIPNREntry{}

	for _, verse := range verses {
		for _, name := range verse.Names.TIPNR {
			entries[name.ID] = TIPNREntry{TIPNREntry: all.TIPNR[name.ID]}
		}
	}

	ids := slices.Sorted(maps.Keys(all.TIPNR))

	for id, entry := range entries {
		for _, other := range ids {
			if other != id && tipnrName(other) == tipnrName(id) {
				description := cmp.Or(all.TIPNR[other].Description, all.TIPNR[other].OpenBibleName)
				entry.SharesNameWith = append(entry.SharesNameWith, Namesake{other, description})
			}
		}

		entries[id] = entry
	}

	return entries
}

// tipnrName returns "Haran" for "Haran@Gen.11.26-".
func tipnrName(id string) string {
	name, _, _ := strings.Cut(id, "@")

	return name
}

// newOpenBible adds the possible sites of the places in the verses, which can be ancient
// places too. It does not add the sites of those.
func newOpenBible(all *sources.Sources, verses []Verse) OpenBible {
	named := map[string]source.AncientPlace{}

	for _, verse := range verses {
		for _, id := range verse.Places.OpenBible {
			named[id] = all.AncientPlaces[id]
		}
	}

	ancient, modern := maps.Clone(named), map[string]source.ModernPlace{}

	for _, place := range named {
		for _, site := range place.Sites {
			if site.ID == "" { // it has a label, such as "not_a_place"
				continue
			}

			if place, ok := all.ModernPlaces[site.ID]; ok {
				modern[site.ID] = place
			} else {
				ancient[site.ID] = all.AncientPlaces[site.ID]
			}
		}
	}

	return OpenBible{AncientPlaces: ancient, ModernPlaces: modern}
}

// newNames names the entries, and everyone and everything they link to. It leaves out
// their verses.
func newNames(all *sources.Sources, theographic Theographic) map[string]string {
	var ids []string

	for _, person := range theographic.People {
		fields := person.Fields
		ids = append(ids, person.ID)
		ids = slices.Concat(ids, fields.BirthPlace, fields.DeathPlace, fields.Father, fields.Mother, fields.Partners,
			fields.Siblings, fields.HalfSiblingsSameFather, fields.HalfSiblingsSameMother, fields.MemberOf)
	}

	for _, place := range theographic.Places {
		ids = append(ids, place.ID)
		ids = slices.Concat(ids, place.Fields.OtherNames, place.Fields.PartOf)
	}

	for _, group := range theographic.Groups {
		ids = append(ids, group.ID)
		ids = slices.Concat(ids, group.Fields.Members, group.Fields.PartOf)
	}

	for _, event := range theographic.Events {
		fields := event.Fields
		ids = append(ids, event.ID)
		ids = slices.Concat(ids, fields.Participants, fields.Groups, fields.Locations, fields.PartOf, fields.Predecessor)
	}

	names := make(map[string]string, len(ids))
	for _, id := range ids {
		names[id] = theographicName(all, id)
	}

	return names
}

// theographicName returns "Haran (brother of Abraham)" for a person.
func theographicName(all *sources.Sources, id string) string {
	return cmp.Or(
		all.TheographicPeople[id].Fields.DisplayTitle,
		all.TheographicPlaces[id].Fields.DisplayTitle,
		all.TheographicGroups[id].Fields.Name,
		all.TheographicEvents[id].Fields.Title,
	)
}
