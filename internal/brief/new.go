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

// New gathers what the sources say about a chapter. The sources must have passed Check.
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

		id := fmt.Sprintf("%s.%d.%s", chapter.Book.Code, chapter.Number, verse.Number)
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

// newTheographic lists each entry when a verse first names it, then the other groups that
// the people are members of.
func newTheographic(all *sources.Sources, verses []Verse) Theographic {
	var theographic Theographic

	seen := map[string]bool{}

	for _, verse := range verses {
		for _, id := range verse.Names.Theographic {
			if seen[id] {
				continue
			}

			seen[id] = true

			if person, ok := all.TheographicPeople[id]; ok {
				theographic.People = append(theographic.People, person)
			} else {
				theographic.Groups = append(theographic.Groups, all.TheographicGroups[id])
			}
		}

		for _, id := range verse.Places.Theographic {
			if !seen[id] {
				seen[id] = true
				theographic.Places = append(theographic.Places, all.TheographicPlaces[id])
			}
		}

		for _, id := range verse.Events {
			if !seen[id] {
				seen[id] = true
				theographic.Events = append(theographic.Events, all.TheographicEvents[id])
			}
		}
	}

	for _, person := range theographic.People {
		for _, id := range person.Fields.MemberOf {
			if !seen[id] {
				seen[id] = true
				theographic.Groups = append(theographic.Groups, all.TheographicGroups[id])
			}
		}
	}

	return theographic
}

// newTIPNREntries lists each entry when a verse first names it, with the others that have
// the same name.
func newTIPNREntries(all *sources.Sources, verses []Verse) []TIPNREntry {
	namesakes := map[string][]Namesake{}

	for _, id := range slices.Sorted(maps.Keys(all.TIPNR)) {
		entry := all.TIPNR[id]
		name := tipnrName(id)
		namesakes[name] = append(namesakes[name], Namesake{id, cmp.Or(entry.Description, entry.OpenBibleName)})
	}

	var entries []TIPNREntry

	seen := map[string]bool{}

	for _, verse := range verses {
		for _, name := range verse.Names.TIPNR {
			if seen[name.ID] {
				continue
			}

			seen[name.ID] = true
			entry := TIPNREntry{TIPNREntry: all.TIPNR[name.ID]}

			for _, namesake := range namesakes[tipnrName(name.ID)] {
				if namesake.ID != name.ID {
					entry.SharesNameWith = append(entry.SharesNameWith, namesake)
				}
			}

			entries = append(entries, entry)
		}
	}

	return entries
}

// tipnrName returns "Haran" for "Haran@Gen.11.26-".
func tipnrName(id string) string {
	name, _, _ := strings.Cut(id, "@")

	return name
}

// newOpenBible lists each place when a verse first names it, then their possible sites,
// which can be ancient places too. It does not add the sites of those.
func newOpenBible(all *sources.Sources, verses []Verse) OpenBible {
	var named, ancientSites []source.AncientPlace

	var modernSites []source.ModernPlace

	seen := map[string]bool{}

	for _, verse := range verses {
		for _, id := range verse.Places.OpenBible {
			if !seen[id] {
				seen[id] = true
				named = append(named, all.AncientPlaces[id])
			}
		}
	}

	for _, place := range named {
		for _, site := range place.Sites {
			if site.ID == "" || seen[site.ID] { // a label, such as "not_a_place", has no ID
				continue
			}

			seen[site.ID] = true

			if modern, ok := all.ModernPlaces[site.ID]; ok {
				modernSites = append(modernSites, modern)
			} else {
				ancientSites = append(ancientSites, all.AncientPlaces[site.ID])
			}
		}
	}

	return OpenBible{AncientPlaces: slices.Concat(named, ancientSites), ModernPlaces: modernSites}
}

// newNames names the entries, and everyone and everything they link to. It leaves out the
// verses of people and places, which Save does too.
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
		ids = slices.Concat(ids, fields.Participants, fields.Groups, fields.Locations, fields.PartOf, fields.Predecessor,
			fields.Verses)
	}

	names := make(map[string]string, len(ids))
	for _, id := range ids {
		names[id] = theographicName(all, id)
	}

	return names
}

// theographicName returns "Haran (brother of Abraham)" for a person, or "Gen.11.26" for a verse.
func theographicName(all *sources.Sources, id string) string {
	return cmp.Or(
		all.TheographicPeople[id].Fields.DisplayTitle,
		all.TheographicPlaces[id].Fields.DisplayTitle,
		all.TheographicGroups[id].Fields.Name,
		all.TheographicEvents[id].Fields.Title,
		all.TheographicVerses[id].Fields.OSISRef,
	)
}
