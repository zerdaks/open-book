package site

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/vault"
)

// a person's page lists what the note stores and what other notes imply.
func TestPages_Person(t *testing.T) {
	pages := fixturePages(t)

	assert.Equal(t, `---
layout: "../../layouts/Entry.astro"
title: "Abraham"
description: "Abraham: facts, relationships and verses."
type: "people"
---

**Person** Also called Abram

- **Father** [Terah](/people/terah/)
- **Spouse** [Sarah](/people/sarah/)
- **Sibling** [Haran (son of Terah)](/people/haran-son-of-terah/)
- **Children** [Isaac](/people/isaac/)
- **Member of** [Hebrews](/groups/hebrews/)

## Family tree

1. [Terah](/people/terah/)
2. **Abraham**

- [Isaac](/people/isaac/)

## Events

- [Journey from Ur to Haran](/events/journey-from-ur-to-haran/)
- [Journey from Haran to Canaan](/events/journey-from-haran-to-canaan/)
- [Abraham's journey to Canaan](/events/abrahams-journey-to-canaan/)

## Mentioned in

- [Genesis 12:1](/bible/genesis/12/#v1) Then the LORD said to **Abram**, “Leave your country, your kindred, and your father’s household, and go to the land I will show you.
- [Genesis 12:4](/bible/genesis/12/#v4) So **Abram** departed, as the LORD had directed him, and Lot went with him. **Abram** was seventy-five years old when he left Haran.
- [Genesis 12:5](/bible/genesis/12/#v5) And **Abram** took his wife Sarai, his nephew Lot, and all the possessions and people they had acquired in Haran, and set out for the land of Canaan. When they came to the land of Canaan,

## Sources

[Theographic Bible Metadata](/credits/), [TIPNR](/credits/), [Wikidata](/credits/)
`, pages["people/abraham.md"])
}

// the other types show their own facts, and a name with no note is plain text.
func TestPages_OtherEntries(t *testing.T) {
	pages := fixturePages(t)

	assert.Contains(t, pages["places/haran-city.md"], "**Place** Also called Haran\n\n"+
		"- **Located in** Paddan Aram\n- **Coordinate location** 36.8667, 39.0333 · "+
		"[View map](https://www.openstreetmap.org/?mlat=36.8667&mlon=39.0333#map=8/36.8667/39.0333)\n"+
		"- **Coordinate confidence** 922 out of 1000 _from OpenBible.info_\n- **Certainty** probable\n\n## Events\n")
	assert.Contains(t, pages["groups/hebrews.md"], "**Group**\n\n- **Members** [Abraham](/people/abraham/)\n- **Part of** Semites\n")
	assert.Contains(t, pages["events/journey-from-ur-to-haran.md"], "- **Date** 2092 BC _traditional chronology_\n")
	assert.Contains(t, pages["events/journey-from-ur-to-haran.md"],
		"- **Followed by** [Journey from Haran to Canaan](/events/journey-from-haran-to-canaan/)\n\n## Verses\n\nGenesis 11:31\n")
	assert.Contains(t, pages["events/abrahams-journey-to-canaan.md"], "Genesis 11:31–32, [Genesis 12:1–5](/bible/genesis/12/#v1)\n")
	assert.Contains(t, pages["periods/patriarchal-age.md"], "- **Date** 2166 BC to 1805 BC _traditional chronology_\n"+
		"- **Follows** Primeval History\n\n## Events\n\n- [Abraham's journey to Canaan](/events/abrahams-journey-to-canaan/)\n")
}

// a place's page says it has a map, with the type and certainty words for its
// bar, and leaves what the map draws to places.json.
func TestPages_Map(t *testing.T) {
	place := func(types string) string {
		return pagesOf(t, []vault.Note{note(t, "places/canaan.md", "---\naliases:\n  - Canaan\nplace_type:\n"+types+
			"coordinate_location: [32.5, 35]\ncoordinate_confidence: 703\ncertainty: probable\nverse_count: 76\n---\n")})["places/canaan.md"]
	}

	region := place("  - region\n")
	assert.Contains(t, region, "\nmap: true\nkind: \"region\"\ncertainty: \"probable\"\n---\n")
	assert.Contains(t, region, "- **Coordinate confidence** 703 out of 1000 _from OpenBible.info_\n")
	assert.Contains(t, place("  - region\n  - settlement\n"), "\nkind: \"settlement\"\n")
	assert.Contains(t, place("  - special\n  - river\n"), "\nkind: \"river\"\n")
	assert.NotContains(t, place("  - special\n"), "\nkind:")
	assert.NotContains(t, fixturePages(t)["people/abraham.md"], "\nmap:")
	assert.Contains(t, fixturePages(t)["places/haran-city.md"], "\nmap: true\n")
}

// the text of a note follows its facts, as Markdown with its links converted.
func TestPages_EntryText(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		note(t, "people/shelah.md", "---\naliases:\n  - Shelah\ndate_of_birth: 5\nchronology: traditional\nsources:\n  - TIPNR\n---\n\n"+
			"*See* [[arphaxad|Arphaxad]] and [[luke-3#^v36|Luke 3:36]].\n"),
		note(t, "people/arphaxad.md", "---\naliases:\n  - Arphaxad\n---\n"),
	})

	assert.Contains(t, pages["people/shelah.md"], "- **Date of birth** AD 5 _traditional chronology_\n\n"+
		"*See* [Arphaxad](/people/arphaxad/) and Luke 3:36.\n\n## Sources\n")
}

// borderNote returns a border note of Canaan citing a verse of a chapter.
func borderNote(t *testing.T, name, chapter string, verse, style int, places ...string) vault.Note {
	t.Helper()

	var links strings.Builder
	for _, p := range places {
		links.WriteString("  - \"[[" + p + "]]\"\n")
	}

	return note(t, "borders/"+name+".md", fmt.Sprintf("---\naliases:\n  - Canaan\ninstance_of: border\nborder_of: \"[[canaan]]\"\n"+
		"border_places:\n%sstyle: %d\nverses:\n  - \"[[%s#^v%d|%s:%d]]\"\n---\n",
		links.String(), style, chapter, verse, readableChapter(chapter), verse))
}

// readableChapter turns "genesis-10" into "Genesis 10".
func readableChapter(chapter string) string {
	book, number, _ := strings.Cut(chapter, "-")

	return strings.ToUpper(book[:1]) + book[1:] + " " + number
}

// borderPlace returns a place note at the coordinates, or without any.
func borderPlace(t *testing.T, name, at string) vault.Note {
	t.Helper()

	location := ""
	if at != "" {
		location = "coordinate_location: " + at + "\n"
	}

	return note(t, "places/"+name+".md", "---\naliases:\n  - "+name+"\n"+location+"---\n")
}

// outlinesOf returns the outlines places.json gives the place at href.
func outlinesOf(t *testing.T, notes []vault.Note, href string) []outline {
	t.Helper()

	places, err := Places(notes)
	require.NoError(t, err)

	for _, p := range places {
		if p.Href == href {
			return p.Outlines
		}
	}

	return nil
}

// a region's map gets each outline in Bible order, leaving out one with a place
// lacking coordinates, and its page links every description's verses.
func TestPages_Outlines(t *testing.T) {
	places := []vault.Note{
		borderPlace(t, "canaan", "[32.5, 35]"),
		borderPlace(t, "sidon", "[33.56, 35.37]"),
		borderPlace(t, "gaza", "[31.5, 34.46]"),
		borderPlace(t, "lasha", "[31.6, 35.5]"),
		borderPlace(t, "zedad", ""),
		note(t, "bible/genesis/genesis-10.md", "---\naliases:\n  - Genesis 10\n---\n19 Canaan. ^v19\n"),
	}

	genesis := [][]any{{33.56, 35.37}, {31.5, 34.46}, {31.6, 35.5}}

	one := append(slices.Clone(places), borderNote(t, "canaan-genesis-10-19", "genesis-10", 19, 1, "sidon", "gaza", "lasha"))
	onePages := pagesOf(t, one)

	assert.Equal(t, []outline{{Label: "Genesis 10:19", Style: 1, Coordinates: genesis}}, outlinesOf(t, one, "/places/canaan/"))
	assert.Contains(t, onePages["places/canaan.md"], "- **Borders** [Genesis 10:19](/bible/genesis/10/#v19)\n")
	assert.NotContains(t, onePages, "borders/canaan-genesis-10-19.md")
	assert.NotContains(t, onePages["bible/genesis/10.md"], "canaan-genesis-10-19", "a border is no event in the margin")
	assert.Empty(t, outlinesOf(t, one, "/places/sidon/"))

	two := append(slices.Clone(places),
		borderNote(t, "canaan-numbers-34-2", "numbers-34", 2, 2, "lasha", "gaza", "sidon"),
		borderNote(t, "canaan-genesis-10-19", "genesis-10", 19, 1, "sidon", "gaza", "lasha"))

	assert.Equal(t, []outline{
		{Label: "Genesis 10:19", Style: 1, Coordinates: genesis},
		{Label: "Numbers 34:2", Style: 2, Coordinates: [][]any{{31.6, 35.5}, {31.5, 34.46}, {33.56, 35.37}}},
	}, outlinesOf(t, two, "/places/canaan/"))
	assert.Contains(t, pagesOf(t, two)["places/canaan.md"], "- **Borders** [Genesis 10:19](/bible/genesis/10/#v19), Numbers 34:2\n")

	incomplete := append(slices.Clone(places),
		borderNote(t, "canaan-numbers-34-7", "numbers-34", 7, 1, "sidon", "zedad", "gaza"))

	assert.Empty(t, outlinesOf(t, incomplete, "/places/canaan/"))
	assert.Contains(t, pagesOf(t, incomplete)["places/canaan.md"], "- **Borders** Numbers 34:7\n")
	assert.NotContains(t, pagesOf(t, incomplete)["places/canaan.md"], "outlines")
}

// each relationship is one the note schemas have, and they title every fact a
// page shows.
func TestFacts_NamedBySchemas(t *testing.T) {
	for _, f := range facts {
		assert.NotEmpty(t, vault.Title(f.name), f.name)

		if len(f.from) > 0 {
			assert.ElementsMatch(t, vault.DerivedFrom(f.name), f.from, f.name)

			continue
		}

		isStored := false
		for _, kind := range kinds {
			isStored = isStored || vault.Stores(strings.ToLower(kind), f.name)
		}

		assert.True(t, isStored, "%s: no schema stores it", f.name)
	}

	for _, name := range []string{
		"date_of_birth", "date_of_death", "point_in_time", "borders",
		"coordinate_location", "coordinate_confidence", "certainty",
	} {
		assert.NotEmpty(t, vault.Title(name), name)
	}

	assert.Equal(t, vault.Title("point_in_time"), vault.Title("start_time"))
	assert.Equal(t, vault.Title("point_in_time"), vault.Title("end_time"))
}
