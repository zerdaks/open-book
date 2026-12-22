package site

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/vault"
)

// fixturePages returns the pages generated from the fixture vault.
func fixturePages(t *testing.T) map[string]string {
	t.Helper()

	notes, err := vault.ReadVault(os.DirFS("../vault/testdata/vault"))
	require.NoError(t, err)

	return pagesOf(t, notes)
}

// pagesOf generates the pages of notes and returns them by path.
func pagesOf(t *testing.T, notes []vault.Note) map[string]string {
	t.Helper()

	pages, err := Pages(notes, "# Credits\n\nThe sources.\n")
	require.NoError(t, err)

	byPath := make(map[string]string, len(pages))
	for _, p := range pages {
		byPath[p.Path] = p.Contents

		assert.NotContains(t, p.Contents, "- **** ", "%s: a fact has no title in the schemas", p.Path)
	}

	return byPath
}

// note parses a note written in a test.
func note(t *testing.T, notePath, contents string) vault.Note {
	t.Helper()

	n, err := vault.ParseNote(notePath, []byte(contents))
	require.NoError(t, err)

	return n
}

// html matches the start of an HTML tag, comment or declaration.
var html = regexp.MustCompile(`<[A-Za-z/!?]`)

// the fixture chapter becomes one plain Markdown page at its book and
// number, with its verses numbered, each with its ID, its block IDs gone and
// its names linked.
func TestPages_Chapter(t *testing.T) {
	pages := fixturePages(t)

	assert.Equal(t, `---
layout: "../../../layouts/Chapter.astro"
title: "Genesis 12"
description: "Genesis 12: Then the LORD said to Abram, “Leave your country, your kindred, and your father’s household, and go to the land I will show you. I will make…"
---

- [Patriarchal age](/periods/patriarchal-age/ "Period")
- [Abraham's journey to Canaan (1–5)](/events/abrahams-journey-to-canaan/ "Event")
- *Acts 7:2–3*
- +1
  - *Acts 7:2–3* 31
  - *Hebrews 11:8* 24

[**1**](#v1) Then the LORD said to [Abram](/people/abraham/), “Leave your country, your kindred, and your father’s household, and go to the land I will show you. {#v1}

[**2**](#v2) I will make you into a great nation, and I will bless you; I will make your name great, so that you will be a blessing. {#v2}

- *Galatians 3:8* (-2)

[**3**](#v3) I will bless those who bless you and curse those who curse you; and all the families of the earth will be blessed through you.” {#v3}

- [Journey from Haran to Canaan (4–5)](/events/journey-from-haran-to-canaan/ "Event")

[**4**](#v4) So [Abram](/people/abraham/) departed, as the LORD had directed him, and Lot went with him. [Abram](/people/abraham/) was seventy-five years old when he left [Haran](/places/haran-city/). {#v4}

[**5**](#v5) And [Abram](/people/abraham/) took his wife [Sarai](/people/sarah/), his nephew Lot, and all the possessions and people they had acquired in [Haran](/places/haran-city/), and set out for the land of Canaan. When they came to the land of Canaan, {#v5}
`, pages["bible/genesis/12.md"])
}

// no page contains HTML or a block ID.
func TestPages_NoHTML(t *testing.T) {
	for p, contents := range fixturePages(t) {
		assert.NotRegexp(t, html, contents, p)
		assert.NotContains(t, contents, "^v", p)
	}
}

// a verse the translation leaves out says so after its number.
func TestPages_VerseWithoutText(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		note(t, "bible/matthew/matthew-17.md",
			"---\naliases:\n  - Matthew 17\n---\n\n20 Before. ^v20\n\n21  ^v21\n\n22 After. ^v22\n"),
	})

	assert.Contains(t, pages["bible/matthew/17.md"],
		"\n[**20**](#v20) Before. {#v20}\n\n[**21**](#v21) *Not in the Berean Standard Bible's text.* {#v21}\n\n[**22**](#v22) After. {#v22}\n")
}

// chapters link to the previous and next imported chapters in canonical
// order, across books.
func TestPages_PreviousAndNext(t *testing.T) {
	chapter := "---\naliases:\n  - %s\n---\n\n1 Text. ^v1\n"
	pages := pagesOf(t, []vault.Note{
		note(t, "bible/exodus/exodus-1.md", strings.Replace(chapter, "%s", "Exodus 1", 1)),
		note(t, "bible/genesis/genesis-12.md", strings.Replace(chapter, "%s", "Genesis 12", 1)),
		note(t, "bible/genesis/genesis-2.md", strings.Replace(chapter, "%s", "Genesis 2", 1)),
	})

	assert.Contains(t, pages["bible/genesis/2.md"],
		"title: \"Genesis 2\"\ndescription: \"Genesis 2: Text.\"\nnext: {\"title\":\"Genesis 12\",\"href\":\"/bible/genesis/12/\"}\n---")
	assert.Contains(t, pages["bible/genesis/12.md"],
		"previous: {\"title\":\"Genesis 2\",\"href\":\"/bible/genesis/2/\"}\n"+
			"next: {\"title\":\"Exodus 1\",\"href\":\"/bible/exodus/1/\"}\n")
	assert.Contains(t, pages["bible/exodus/1.md"],
		"previous: {\"title\":\"Genesis 12\",\"href\":\"/bible/genesis/12/\"}\n---")
	assert.NotContains(t, pages["bible/exodus/1.md"], "next:")

	assert.Equal(t, `---
layout: "../layouts/Page.astro"
title: "Chapters"
headTitle: "Open Book: the Bible with its people, places and events"
description: "Read the Bible with its people, places, groups, events, periods and cross-references shown beside the text."
---

## Genesis

- [2](/bible/genesis/2/)
- [12](/bible/genesis/12/)

## Exodus

- [1](/bible/exodus/1/)

Browse [0 people](/people/), [0 places](/places/), [0 groups](/groups/), [0 events](/events/) and [0 periods](/periods/).
`, pages["index.md"])
}

// a cross-reference to an imported chapter links to its verse,
// and every cross-reference shows its score.
func TestPages_CrossReferenceToImportedChapter(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		note(t, "bible/genesis/genesis-12.md", `---
aliases:
  - Genesis 12
---

1 Text. ^v1

## Cross-references

- Verse 1: [[hebrews-11#^v8|Hebrews 11:8]] (24), [[acts-7#^v2|Acts 7:2–3]] (-2)
`),
		note(t, "bible/hebrews/hebrews-11.md", "---\naliases:\n  - Hebrews 11\n---\n\n8 Text. ^v8\n"),
	})

	assert.Contains(t, pages["bible/genesis/12.md"],
		"\n- [Hebrews 11:8](/bible/hebrews/11/#v8) (24)\n- *Acts 7:2–3* (-2)\n\n[**1**](#v1) Text. {#v1}\n")
	assert.NotContains(t, pages["bible/genesis/12.md"], "Cross-references")
}

// a verse with more than three cross-references shows the first three, then
// counts the rest and lists them all with their scores.
func TestPages_ManyCrossReferences(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		note(t, "bible/genesis/genesis-12.md", `---
aliases:
  - Genesis 12
---

1 Text. ^v1

## Cross-references

- Verse 1: [[acts-7#^v2|Acts 7:2]] (9), [[acts-7#^v3|Acts 7:3]] (8), [[acts-7#^v4|Acts 7:4]] (7), [[acts-7#^v5|Acts 7:5]] (-1)
`),
	})

	assert.Contains(t, pages["bible/genesis/12.md"], `
- *Acts 7:2*
- *Acts 7:3*
- *Acts 7:4*
- +1
  - *Acts 7:2* 9
  - *Acts 7:3* 8
  - *Acts 7:4* 7
  - *Acts 7:5* -1

[**1**](#v1) Text. {#v1}
`)
}

// text that Markdown would read as formatting, HTML or attributes is escaped.
func TestPages_Escapes(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		note(t, "bible/genesis/genesis-1.md", `---
aliases:
  - Genesis 1
---

1 A <b>bold</b> *claim* & [[abraham|Abram_]] {x}. ^v1
`),
	})

	assert.Contains(t, pages["bible/genesis/1.md"],
		`[**1**](#v1) A \<b\>bold\</b\> \*claim\* \& Abram\_ \{x\}. {#v1}`)
}

// a chapter of a book whose name has hyphens is at the book and its number.
func TestPages_HyphenatedBook(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		note(t, "bible/1-samuel/1-samuel-17.md", "---\naliases:\n  - 1 Samuel 17\n---\n\n1 Text. ^v1\n"),
	})

	assert.Contains(t, pages, "bible/1-samuel/17.md")
	assert.Contains(t, pages["index.md"], "- [17](/bible/1-samuel/17/)")
}

// a chapter note whose name is not a chapter stops the site.
func TestPages_BadChapterName(t *testing.T) {
	_, err := Pages([]vault.Note{note(t, "bible/genesis/intro.md", "---\n---\n")}, "")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "bible/genesis/intro.md")
}

// the index says when there are no chapters yet.
func TestPages_EmptyIndex(t *testing.T) {
	pages := pagesOf(t, nil)

	assert.Contains(t, pages["index.md"], "\n---\n\nNo chapters have been imported yet.\n")
}

// the index ends with a sentence linking to each list, saying how many entries
// it holds, in the singular for one.
func TestPages_IndexCounts(t *testing.T) {
	pages := fixturePages(t)
	assert.Contains(t, pages["index.md"], "\n\nBrowse [5 people](/people/), [1 place](/places/), [1 group](/groups/), "+
		"[3 events](/events/) and [1 period](/periods/).\n")
}

// the credits page lists every source in CREDITS.md, under its heading as
// title.
func TestPages_Credits(t *testing.T) {
	credits, err := os.ReadFile("../../CREDITS.md")
	require.NoError(t, err)

	pages, err := Pages(nil, string(credits))
	require.NoError(t, err)

	var page string

	for _, p := range pages {
		if p.Path == "credits.md" {
			page = p.Contents
		}
	}

	assert.True(t, strings.HasPrefix(page, "---\nlayout: \"../layouts/Page.astro\"\ntitle: \"Credits\"\ndescription: "))
	assert.NotContains(t, page, "# Credits")
	assert.Contains(t, page, "CC BY-SA 4.0")

	row := regexp.MustCompile(`(?m)^\| \[([^\]]+)\]`)
	rows := row.FindAllStringSubmatch(string(credits), -1)
	require.Len(t, rows, 7)

	for _, r := range rows {
		assert.Contains(t, page, r[0], r[1])
	}
}

// a highlight is marked in its chapter, links included, and nowhere else.
func TestPages_Highlight(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		note(t, "bible/genesis/genesis-1.md",
			"---\naliases:\n  - Genesis 1\n---\n\n1 ==So [[abraham|Abram]]== went, ==as told.== ^v1\n"),
		note(t, "people/abraham.md", "---\naliases:\n  - Abraham\n---\n"),
	})

	assert.Contains(t, pages["bible/genesis/1.md"],
		"[**1**](#v1) <mark>So [Abram](/people/abraham/)</mark> went, <mark>as told.</mark> {#v1}\n")
	assert.Contains(t, pages["bible/genesis/1.md"], `description: "Genesis 1: So Abram went, as told."`)
	assert.Contains(t, pages["people/abraham.md"], " So **Abram** went, as told.\n")
}
