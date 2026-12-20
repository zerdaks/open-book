package site

import (
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
layout: "../../layouts/List.astro"
title: "People"
description: "Every person in Open Book, the most named first."
type: "people"
---

Most named first, by the number of verses that name them in the whole Bible, according to [Theographic Bible Metadata](/credits/).

- [Abraham](/people/abraham/) _277_
- [Arphaxad](/people/arphaxad/) _10_
- [Terah](/people/terah/) _10_
- [Iscah](/people/iscah/) _1_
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
		"- [Babylon](/places/babylon/) _257_\n- [Ur](/places/ur/) _4_\n")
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
layout: "../../layouts/List.astro"
title: "Events"
description: "Every event in Open Book, in order of date."
type: "events"
---

Traditional chronology

## 1st century BC

- _4 BC_ [Birth of Jesus](/events/birth-of-jesus/)

## 1st century AD

- _AD 30_ [Holy Week](/events/holy-week/)
  - _AD 30_ [Triumphal Entry](/events/triumphal-entry/)
  - _AD 30_ [Last Supper](/events/last-supper/)
    - [Foot washing](/events/foot-washing/)
- _AD 30_ [Pentecost](/events/pentecost/)

## Undated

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

	assert.Contains(t, pages["periods/index.md"], "\n---\n\nTraditional chronology\n\n## ")
	assert.Contains(t, pages["periods/index.md"], "[Patriarchal age](/periods/patriarchal-age/)\n")

	pages = pagesOf(t, []vault.Note{
		note(t, "periods/b.md", "---\naliases:\n  - B\ninstance_of: period\nstart_time: -1921\nend_time: -1491\n---\n"),
		note(t, "periods/a.md", "---\naliases:\n  - A\ninstance_of: period\nstart_time: -2446\nend_time: -1846\n---\n"),
	})

	assert.Contains(t, pages["periods/index.md"],
		"\n\n## 25th century BC\n\n- _2446 BC to 1846 BC_ [A](/periods/a/)\n\n"+
			"## 20th century BC\n\n- _1921 BC to 1491 BC_ [B](/periods/b/)\n")
}

// a century heading names the century an entry starts in, and a part stays
// under its larger event across centuries, and an undated event under the one
// it follows.
func TestPages_CenturyHeadings(t *testing.T) {
	event := func(name, extra string) vault.Note {
		return note(t, "events/"+name+".md", "---\naliases:\n  - "+name+"\ninstance_of: event\n"+extra+"---\n")
	}

	pages := pagesOf(t, []vault.Note{
		event("e2001", "point_in_time: -2001\n"),
		event("e2000", "point_in_time: -2000\n"),
		event("e1", "point_in_time: -1\n"),
		event("a1", "point_in_time: 1\n"),
		event("a100", "point_in_time: 100\n"),
		event("a101", "point_in_time: 101\n"),
		event("a1011", "point_in_time: 1011\n"),
		event("a2022", "point_in_time: 2022\n"),
		event("after", "follows: \"[[a101]]\"\n"),
		event("lone", ""),
		event("part", "part_of: \"[[e2001]]\"\npoint_in_time: 1050\n"),
	})

	headings := regexp.MustCompile(`(?m)^## .*$`).FindAllString(pages["events/index.md"], -1)
	assert.Equal(t, []string{
		"## 21st century BC", "## 20th century BC", "## 1st century BC", "## 1st century AD",
		"## 2nd century AD", "## 11th century AD", "## 21st century AD", "## Undated",
	}, headings)
	assert.Contains(t, pages["events/index.md"], "## 21st century BC\n\n- _2001 BC_ [e2001](/events/e2001/)\n"+
		"  - _AD 1050_ [part](/events/part/)\n\n")
	assert.Contains(t, pages["events/index.md"], "## 2nd century AD\n\n- _AD 101_ [a101](/events/a101/)\n"+
		"- [after](/events/after/)\n\n## 11th century AD")
	assert.Contains(t, pages["events/index.md"], "## Undated\n\n- [lone](/events/lone/)\n")
}

func TestOrdinal(t *testing.T) {
	for n, want := range map[int]string{1: "1st", 2: "2nd", 3: "3rd", 4: "4th", 11: "11th", 12: "12th", 13: "13th",
		21: "21st", 22: "22nd", 23: "23rd", 111: "111th", 101: "101st"} {
		assert.Equal(t, want, ordinal(n))
	}
}

// an event Theographic lacks, with verses but no date or other links, shows in
// its verses' margin and among the undated events.
func TestPages_EventFromWikipedia(t *testing.T) {
	notes, err := vault.ReadVault(os.DirFS("../vault/testdata/vault"))
	require.NoError(t, err)

	pages := pagesOf(t, append(notes, note(t, "events/lech-lecha.md", `---
aliases:
  - Lech-Lecha
instance_of: event
verses:
  - "[[genesis-12#^v1|Genesis 12:1–3]]"
sources:
  - Wikipedia
  - Wikidata
wikidata: Q1
---
`)))

	assert.Contains(t, pages["bible/genesis/12.md"], `- [Lech-Lecha (1–3)](/events/lech-lecha/ "Event")`)
	assert.Regexp(t, `## Undated\n(.*\n)*- \[Lech-Lecha\]\(/events/lech-lecha/\)\n`, pages["events/index.md"])
}
