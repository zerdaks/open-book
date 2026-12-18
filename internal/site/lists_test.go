package site

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/vault"
)

// counted writes a person note with a verse count, or none when count is "".
func counted(t *testing.T, name, alias, count string) vault.Note {
	t.Helper()

	properties := "aliases:\n  - " + alias + "\ninstance_of: person\n"
	if count != "" {
		properties += "verse_count: " + count + "\n"
	}

	return note(t, "people/"+name+".md", "---\n"+properties+"---\n")
}

// people are listed most named first, ties by name, those without a count
// last; each line shows the count.
func TestPages_PeopleList(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		counted(t, "terah", "Terah", "10"),
		counted(t, "iscah", "Iscah", "1"),
		counted(t, "lot", "Lot", ""),
		counted(t, "abraham", "Abraham", "277"),
		counted(t, "arphaxad", "Arphaxad", "10"),
		counted(t, "eber", "Eber", ""),
	})

	assert.Equal(t, `---
layout: "../../layouts/Page.astro"
title: "People"
description: "Every person in Open Book, the most named first."
---

Most named first, by the number of verses that name them in the whole Bible, according to [Theographic Bible Metadata](/credits/).

- [Abraham](/people/abraham/) _named in 277 verses_
- [Arphaxad](/people/arphaxad/) _named in 10 verses_
- [Terah](/people/terah/) _named in 10 verses_
- [Iscah](/people/iscah/) _named in 1 verse_
- [Eber](/people/eber/)
- [Lot](/people/lot/)
`, pages["people/index.md"])
}

// places are listed like people, and groups by name.
func TestPages_PlacesAndGroupsLists(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		note(t, "places/ur.md", "---\naliases:\n  - Ur\ninstance_of: place\nverse_count: 4\n---\n"),
		note(t, "places/babylon.md", "---\naliases:\n  - Babylon\ninstance_of: place\nverse_count: 257\n---\n"),
		note(t, "groups/hebrews.md", "---\naliases:\n  - Hebrews\ninstance_of: group\n---\n"),
		note(t, "groups/chaldeans.md", "---\naliases:\n  - Chaldeans\ninstance_of: group\n---\n"),
	})

	assert.Contains(t, pages["places/index.md"],
		"- [Babylon](/places/babylon/) _named in 257 verses_\n- [Ur](/places/ur/) _named in 4 verses_\n")
	assert.Contains(t, pages["groups/index.md"], "---\n\n- [Chaldeans](/groups/chaldeans/)\n- [Hebrews](/groups/hebrews/)\n")
}

// a list with no entries says so.
func TestPages_EmptyLists(t *testing.T) {
	pages := pagesOf(t, nil)

	assert.Contains(t, pages["people/index.md"], "\n---\n\nNo people have been imported yet.\n")
	assert.Contains(t, pages["places/index.md"], "\n---\n\nNo places have been imported yet.\n")
	assert.Contains(t, pages["groups/index.md"], "\n---\n\nNo groups have been imported yet.\n")
	assert.Contains(t, pages["events/index.md"], "\n---\n\nNo events have been imported yet.\n")
	assert.Contains(t, pages["periods/index.md"], "\n---\n\nNo periods have been imported yet.\n")
}

// events are listed in order of date, each part under its larger event when
// that is imported, and at its own place otherwise.
func TestPages_EventsList(t *testing.T) {
	event := func(name, alias, extra string) vault.Note {
		return note(t, "events/"+name+".md", "---\naliases:\n  - "+alias+"\ninstance_of: event\n"+extra+"---\n")
	}

	pages := pagesOf(t, []vault.Note{
		event("holy-week", "Holy Week", "point_in_time: 30\n"),
		event("last-supper", "Last Supper", "part_of: \"[[holy-week]]\"\npoint_in_time: 30\nfollows: \"[[triumphal-entry]]\"\n"),
		event("triumphal-entry", "Triumphal Entry", "part_of: \"[[holy-week]]\"\npoint_in_time: 30\n"),
		event("foot-washing", "Foot washing", "part_of: \"[[last-supper]]\"\n"),
		event("birth-of-jesus", "Birth of Jesus", "point_in_time: -4\n"),
		event("pentecost", "Pentecost", "part_of: \"[[early-church]]\"\npoint_in_time: 30\nfollows: \"[[last-supper]]\"\n"),
		event("tower-of-babel", "Tower of Babel", ""),
	})

	assert.Equal(t, `---
layout: "../../layouts/Page.astro"
title: "Events"
description: "Every event in Open Book, in order of date."
---

Traditional chronology

- _4 BC_ [Birth of Jesus](/events/birth-of-jesus/)
- _AD 30_ [Holy Week](/events/holy-week/)
  - _AD 30_ [Triumphal Entry](/events/triumphal-entry/)
  - _AD 30_ [Last Supper](/events/last-supper/)
    - [Foot washing](/events/foot-washing/)
- _AD 30_ [Pentecost](/events/pentecost/)
- [Tower of Babel](/events/tower-of-babel/)
`, pages["events/index.md"])
}

// events whose part_of leads in a circle are each listed at their own place.
func TestPages_EventsListCycle(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		note(t, "events/a.md", "---\naliases:\n  - A\ninstance_of: event\npart_of: \"[[b]]\"\npoint_in_time: 1\n---\n"),
		note(t, "events/b.md", "---\naliases:\n  - B\ninstance_of: event\npart_of: \"[[a]]\"\npoint_in_time: 2\n---\n"),
	})

	assert.Contains(t, pages["events/index.md"], "\n\n- _AD 1_ [A](/events/a/)\n- _AD 2_ [B](/events/b/)\n")
}

// periods are listed in order of date, with their dates.
func TestPages_PeriodsList(t *testing.T) {
	pages := fixturePages(t)

	assert.Contains(t, pages["periods/index.md"], "\n---\n\nTraditional chronology\n\n- ")
	assert.Contains(t, pages["periods/index.md"], "[Patriarchal age](/periods/patriarchal-age/)\n")

	pages = pagesOf(t, []vault.Note{
		note(t, "periods/b.md", "---\naliases:\n  - B\ninstance_of: period\nstart_time: -1921\nend_time: -1491\n---\n"),
		note(t, "periods/a.md", "---\naliases:\n  - A\ninstance_of: period\nstart_time: -2446\nend_time: -1846\n---\n"),
	})

	assert.Contains(t, pages["periods/index.md"],
		"\n\n- _2446 BC to 1846 BC_ [A](/periods/a/)\n- _1921 BC to 1491 BC_ [B](/periods/b/)\n")
}
