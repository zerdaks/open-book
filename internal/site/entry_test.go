package site

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/vault"
)

// a person's page lists what the note stores and what other notes imply.
func TestPages_Person(t *testing.T) {
	pages := fixturePages(t)

	assert.Equal(t, `---
layout: "../../layouts/Entry.astro"
title: "Abraham"
description: "Abraham: facts, relationships and verses."
---

**Person** Also called Abram

- **Father** [Terah](/people/terah/)
- **Spouse** [Sarah](/people/sarah/)
- **Siblings** [Haran (son of Terah)](/people/haran-son-of-terah/)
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
		"- **Located in** Paddan Aram\n- **Coordinates** 36.8667, 39.0333 · "+
		"[View map](https://www.openstreetmap.org/?mlat=36.8667&mlon=39.0333#map=8/36.8667/39.0333)\n"+
		"- **Certainty** probable\n\n## Events\n")
	assert.Contains(t, pages["groups/hebrews.md"], "**Group**\n\n- **Members** [Abraham](/people/abraham/)\n- **Part of** Semites\n")
	assert.Contains(t, pages["events/journey-from-ur-to-haran.md"], "- **Date** 2092 BC _traditional chronology_\n")
	assert.Contains(t, pages["events/journey-from-ur-to-haran.md"],
		"- **Followed by** [Journey from Haran to Canaan](/events/journey-from-haran-to-canaan/)\n\n## Verses\n\nGenesis 11:31\n")
	assert.Contains(t, pages["events/abrahams-journey-to-canaan.md"], "Genesis 11:31–32, [Genesis 12:1–5](/bible/genesis/12/#v1)\n")
	assert.Contains(t, pages["periods/patriarchal-age.md"], "- **Date** 2166 BC to 1805 BC _traditional chronology_\n"+
		"- **Follows** Primeval History\n\n## Events\n\n- [Abraham's journey to Canaan](/events/abrahams-journey-to-canaan/)\n")
}

// a place's page gives the maps its coordinates, kind, certainty and verse count.
func TestPages_Map(t *testing.T) {
	place := func(types string) string {
		return pagesOf(t, []vault.Note{note(t, "places/canaan.md", "---\naliases:\n  - Canaan\nplace_type:\n"+types+
			"coordinate_location: [32.5, 35]\ncoordinate_confidence: 703\ncertainty: probable\nverse_count: 76\n---\n")})["places/canaan.md"]
	}

	region := place("  - region\n")
	assert.Contains(t, region, "\ncoordinates: [32.5,35]\nkind: \"region\"\ncertainty: \"probable\"\nverse_count: 76\n---\n")
	assert.Contains(t, region, "- **Confidence** 703 out of 1000 _from OpenBible.info_\n")
	assert.Contains(t, place("  - region\n  - settlement\n"), "\nkind: \"settlement\"\n")
	assert.Contains(t, place("  - special\n  - river\n"), "\nkind: \"river\"\n")
	assert.NotContains(t, place("  - special\n"), "\nkind:")
	assert.NotContains(t, fixturePages(t)["people/abraham.md"], "coordinates")
	assert.NotContains(t, fixturePages(t)["places/haran-city.md"], "verse_count")
}

// the text of a note follows its facts, as Markdown with its links converted.
func TestPages_EntryText(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		note(t, "people/shelah.md", "---\naliases:\n  - Shelah\ndate_of_birth: 5\nsources:\n  - TIPNR\n---\n\n"+
			"*See* [[arphaxad|Arphaxad]] and [[luke-3#^v36|Luke 3:36]].\n"),
		note(t, "people/arphaxad.md", "---\naliases:\n  - Arphaxad\n---\n"),
	})

	assert.Contains(t, pages["people/shelah.md"], "- **Born** AD 5 _traditional chronology_\n\n"+
		"*See* [Arphaxad](/people/arphaxad/) and Luke 3:36.\n\n## Sources\n")
}
