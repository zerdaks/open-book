# Conventions

How the Open Book vault is organised and what its notes contain. The agent follows
this document when it imports a chapter, and people follow it when they edit notes by
hand. It is the written form of the `vault-model` spec in
`openspec/changes/establish-open-book/specs/`.

## The vault

The vault is the `vault/` folder. It holds only notes and Obsidian's settings
(`vault/.obsidian/`), so that opening it in Obsidian shows no tooling, site or spec
files.

Everything in the vault is published. It holds imported and curated reference content
only: no personal notes, drafts or scratch files.

| Folder                | Holds                                    |
| --------------------- | ---------------------------------------- |
| `vault/bible/<book>/` | one chapter note per chapter of the book |
| `vault/people/`       | one note per person                      |
| `vault/places/`       | one note per place                       |
| `vault/groups/`       | one note per group: tribes, nations      |
| `vault/events/`       | one note per event, journeys included    |
| `vault/periods/`      | one note per period                      |

Cross-references have no notes of their own: they are listed in the chapter they start
from (see [Cross-references](#cross-references)).

## File and note names

Every file and folder name is a slug: lowercase ASCII letters and digits, with words
joined by single hyphens. To make a slug from a name:

1. Lowercase it, and replace accented letters with plain ones (`é` → `e`).
2. Drop apostrophes and other punctuation, brackets included.
3. Join the remaining words with hyphens, with none at the start or end.

The note's name is its file name without `.md`, and links use that name.

| Note              | Readable name               | File                                           |
| ----------------- | --------------------------- | ---------------------------------------------- |
| chapter           | Genesis 12                  | `vault/bible/genesis/genesis-12.md`            |
| chapter           | 1 Samuel 17                 | `vault/bible/1-samuel/1-samuel-17.md`          |
| chapter           | Song of Songs 2             | `vault/bible/song-of-songs/song-of-songs-2.md` |
| person            | Abraham                     | `vault/people/abraham.md`                      |
| person, qualified | Zechariah (son of Jehoiada) | `vault/people/zechariah-son-of-jehoiada.md`    |

### Chapter notes

Each chapter of scripture is exactly one note, named `<book>-<chapter>`, in the folder
of its book: the first chapter of Exodus is `exodus-1`, in `vault/bible/exodus/`.

### Annotation notes

Each person, place, group, event and period note is named by the slug of its common
name: the name most English readers know it by, such as `abraham` rather than `abram`.

Names are unique across the whole vault, not only within a folder, because Obsidian
resolves a link by name alone.

### Qualifiers

When two entities share a name, both notes get a qualifier: the slug of the shortest
description that tells them apart, appended to the name. Prefer, in order: a relation
(`son-of-jehoiada`), a role (`prophet`), a type (`city`, `region`), a place.

- `zechariah-son-of-jehoiada` and `zechariah-prophet`
- `asshur-son-of-shem` and `asshur-city`

No note keeps the bare name once it is shared. When a second entity arrives, rename the
existing note to its qualified name and update every link to it, in verse text and in
front matter alike. Obsidian does this on rename; the agent must do it itself.

## Readable names and aliases

A slug is not a name to show to readers. Each note lists its readable name first in the
`aliases` property, so that Obsidian's link suggestions find it and the site shows it.

- A chapter note's readable name is `<Book> <chapter>`, such as `Genesis 12`.
- An annotation note's readable name is its common name, with any qualifier in
  parentheses, such as `Zechariah (son of Jehoiada)`.

After the readable name, an annotation note lists its other names: other spellings,
earlier or later names, and the bare name if the note is qualified. Searching or linking
any of them in Obsidian then offers the note.

```yaml
aliases:
  - Abraham
  - Abram
```

```yaml
aliases:
  - Zechariah (son of Jehoiada)
  - Zechariah
```

## Chapter notes

A chapter note holds its readable name in front matter, then one paragraph per verse,
then its cross-references.

```markdown
---
aliases:
  - Genesis 12
---

1 … [[abraham|Abram]] … ^v1

2 … ^v2

## Cross-references

- Verse 1: [[acts-7#^v2|Acts 7:2–3]], [[hebrews-11#^v8|Hebrews 11:8]]
- Verse 2: [[genesis-17#^v6|Genesis 17:6]]
```

### Verse blocks

Each verse is its own paragraph: it starts with its verse number and a space, and ends
with a space and its block ID, `^v<number>`. Separate verses with a blank line, because
Obsidian gives a block ID to a whole paragraph, so two verses on adjacent lines would
share one ID.

Any note can then link to a single verse with `[[<book>-<chapter>#^v<number>]]`, and
Obsidian's reading view shows the verse without its block ID.

Verse text is the Berean Standard Bible's, word for word, punctuation included. A verse
the translation splits mid-sentence stays split.

### Cross-references

Cross-references go in a `## Cross-references` section at the end of the chapter note,
one list item per verse that has any, in verse order. Each item starts with `Verse <n>:`
and lists the verses it points to, most relevant first, separated by commas.

- Each link points at a verse block in another chapter and displays its readable
  reference: `[[hebrews-11#^v8|Hebrews 11:8]]`.
- A reference to a range of verses links to its first verse and displays the range:
  `[[acts-7#^v2|Acts 7:2–3]]`.
- A cross-reference is stored only in the chapter it starts from. The chapter it points
  to does not list it back; the site derives the reverse.

## Links

All links are Obsidian wikilinks to a note's name, never to a path or a Markdown link.

### In verse text

Each mention of a person, place or group in a verse links to that entity's note, and
displays the name exactly as the translation writes it. Because note names are slugs,
every link carries display text, even when it matches the readable name:

- "Abram" in Genesis 12:1 is `[[abraham|Abram]]`.
- "Abraham" in Genesis 17:5 is `[[abraham|Abraham]]`.
- A possessive keeps its ending outside the link: `[[abraham|Abram]]'s`.

Link names only: pronouns and descriptions such as "his wife" are not linked.

#### God, Jesus and divine titles

These rules hold in every book, whichever chapters have been imported:

- **God and the Holy Spirit are not linked**, and have no note: "the LORD", "God",
  "the Lord God", "the Spirit of God", "the Holy Spirit" and every other name or title
  for them stay plain text.
- **Jesus is a person** and is linked like one, by name only: "Jesus", "Jesus Christ" and
  "Christ" link to `jesus`, such as `[[jesus|Christ]]`.
- **Titles that can refer to God or to Jesus are never linked**: "the Lord", "the Son",
  "the Lamb", "the Word" and the like. Deciding whom a title means is interpretation,
  which no source states.

For example, "the Lord Jesus Christ" becomes `the Lord [[jesus|Jesus Christ]]`.

### In front matter

A property whose value is another note holds a wikilink to it, quoted, because YAML
reads an unquoted `[` as the start of a list. A property with several values is a list.

```yaml
father: "[[terah]]"
spouse:
  - "[[sarah]]"
  - "[[keturah]]"
```

### Unresolved links

Write a link even if its note does not exist yet. Obsidian shows it as unresolved until
the note is created, and the link then works without being touched. This is how verse
text and cross-references point at entities and chapters not yet imported.

## Annotation notes

An annotation note is front matter followed by an optional body of curated prose.

```markdown
---
aliases:
  - Abraham
  - Abram
instance_of: person
father: "[[terah]]"
spouse:
  - "[[sarah]]"
sources:
  - Theographic Bible Metadata
  - TIPNR
wikidata: Q9181
---
```

### Properties

Properties are named after Wikidata properties: the English label, lowercase, with
spaces replaced by underscores, such as `instance_of`, `time_period` and `start_time`.
Where Wikidata's label is long or split across several properties, we use one short
name and record which Wikidata properties it stands for: `located_in` covers both of
Wikidata's "located in" properties, and `verses` is shorter than its label.

A note uses only the properties below. Every note has `aliases`, and every annotation
note has `instance_of` and `sources`; the rest are recorded when a source states them.
A property is stored only in the note types listed under "Stored in".

| Property              | Stored in             | Value                                           | Wikidata                                                                                                                                                                                 | Derived, never stored                 |
| --------------------- | --------------------- | ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------- |
| `aliases`             | every note            | names, readable name first                      | none: Obsidian's own property                                                                                                                                                            |                                       |
| `instance_of`         | annotation notes      | `person`, `place`, `group`, `event` or `period` | [P31](https://www.wikidata.org/wiki/Property:P31) instance of                                                                                                                            |                                       |
| `father`              | person                | a person                                        | [P22](https://www.wikidata.org/wiki/Property:P22) father                                                                                                                                 | children                              |
| `mother`              | person                | a person                                        | [P25](https://www.wikidata.org/wiki/Property:P25) mother                                                                                                                                 | children                              |
| `spouse`              | person, on both sides | people                                          | [P26](https://www.wikidata.org/wiki/Property:P26) spouse                                                                                                                                 | none: stored on both sides            |
| `sibling`             | person, on both sides | people                                          | [P3373](https://www.wikidata.org/wiki/Property:P3373) sibling                                                                                                                            | none: stored on both sides            |
| `date_of_birth`       | person                | a year                                          | [P569](https://www.wikidata.org/wiki/Property:P569) date of birth                                                                                                                        |                                       |
| `date_of_death`       | person                | a year                                          | [P570](https://www.wikidata.org/wiki/Property:P570) date of death                                                                                                                        |                                       |
| `place_of_birth`      | person                | a place                                         | [P19](https://www.wikidata.org/wiki/Property:P19) place of birth                                                                                                                         | people born there                     |
| `place_of_death`      | person                | a place                                         | [P20](https://www.wikidata.org/wiki/Property:P20) place of death                                                                                                                         | people who died there                 |
| `member_of`           | person                | groups                                          | [P463](https://www.wikidata.org/wiki/Property:P463) member of                                                                                                                            | a group's members                     |
| `part_of`             | group, event          | a group, or an event                            | [P361](https://www.wikidata.org/wiki/Property:P361) part of                                                                                                                              | a group's subgroups, a journey's legs |
| `located_in`          | place                 | a place                                         | [P131](https://www.wikidata.org/wiki/Property:P131) located in the administrative territorial entity; [P706](https://www.wikidata.org/wiki/Property:P706) located in/on physical feature | the places within a place             |
| `coordinate_location` | place                 | latitude and longitude                          | [P625](https://www.wikidata.org/wiki/Property:P625) coordinate location                                                                                                                  |                                       |
| `participant`         | event                 | people and groups                               | [P710](https://www.wikidata.org/wiki/Property:P710) participant                                                                                                                          | a person's or group's events          |
| `location`            | event                 | places                                          | [P276](https://www.wikidata.org/wiki/Property:P276) location                                                                                                                             | the events at a place                 |
| `time_period`         | event                 | a period                                        | [P2348](https://www.wikidata.org/wiki/Property:P2348) time period                                                                                                                        | a period's events                     |
| `follows`             | event, period         | an event, or a period                           | [P155](https://www.wikidata.org/wiki/Property:P155) follows                                                                                                                              | `followed_by`                         |
| `verses`              | event                 | verse links                                     | [P958](https://www.wikidata.org/wiki/Property:P958) section, verse, paragraph, or clause                                                                                                 | a chapter's events                    |
| `point_in_time`       | event, period         | a year                                          | [P585](https://www.wikidata.org/wiki/Property:P585) point in time                                                                                                                        |                                       |
| `start_time`          | event, period         | a year                                          | [P580](https://www.wikidata.org/wiki/Property:P580) start time                                                                                                                           |                                       |
| `end_time`            | event, period         | a year                                          | [P582](https://www.wikidata.org/wiki/Property:P582) end time                                                                                                                             |                                       |
| `sources`             | annotation notes      | source names                                    | [P248](https://www.wikidata.org/wiki/Property:P248) stated in                                                                                                                            |                                       |
| `certainty`           | annotation notes      | `probable` or `possible`                        | [P1480](https://www.wikidata.org/wiki/Property:P1480) sourcing circumstances                                                                                                             |                                       |
| `wikidata`            | annotation notes      | an item ID, such as `Q9181`                     | none: the item itself                                                                                                                                                                    |                                       |
| `theographic_id`      | annotation notes      | the entity's ID in Theographic Bible Metadata   | none: a source's own ID                                                                                                                                                                  |                                       |
| `tipnr_id`            | person, place         | the entity's unique name in TIPNR               | none: a source's own ID                                                                                                                                                                  |                                       |

A value that is a note is a quoted link, and a property that can have several values
(people, groups, places, `verses`, `sources`) is always a list, even with one entry.

- `coordinate_location` is a list of two decimal numbers, latitude then longitude:
  `[31.7767, 35.2345]`.
- `verses` lists the passages an event covers, one link per run of consecutive verses,
  in the same form as a cross-reference: `"[[genesis-12#^v1|Genesis 12:1–5]]"`.
- `member_of` is used for tribes and nations too. Wikidata would use
  [P172](https://www.wikidata.org/wiki/Property:P172) ethnic group for those, but one
  property keeps a person's groups in one place.

### Storing each relationship once

Each relationship is stored in exactly one note: the smaller or later entity names the
larger or earlier one. The table's last column lists the inverses: they are never
stored, Obsidian's backlinks show them unlabelled, and the site derives them.

The exceptions are `spouse` and `sibling`. Both are symmetric, so each is recorded in
both people's notes, and the two must agree: if Abraham's note lists
`spouse: [[sarah]]`, Sarah's lists `spouse: [[abraham]]`. Every sibling the sources name
is recorded this way, whether or not their parents are known.

### Journeys

A journey is an event note. Each leg of it is its own event note, with `part_of`
linking to the journey and `follows` linking to the previous leg. The first leg has no
`follows`.

### Dates

Events and periods record time with `point_in_time` for a single moment, or
`start_time` and `end_time` for a span, never both. A person records `date_of_birth`
and `date_of_death`. A date is a year as a whole number, with years BC negative:
2091 BC is `-2091`. There is no year 0, so 1 BC is `-1`.

### Sources

Every annotation note lists the sources its facts came from in `sources`, by the names
used in `CREDITS.md`. Where an identification is uncertain, such as a disputed modern
location, or the user settled a disagreement between sources, the note records a
`certainty` of `probable` or `possible`; it is left out when the identification is
certain.

A note records the entity's ID in each source that has it: `theographic_id`,
`tipnr_id` and `wikidata`, written exactly as the source writes it. These IDs are how
an import finds the note again (see [Reusing existing notes](#reusing-existing-notes)).

## Checking the vault

`openbook check` checks every note against these conventions. Run it from the
repository root:

```bash
go run ./cmd/openbook check
```

It reads `vault/` unless given another folder, such as the test fixtures:

```bash
go run ./cmd/openbook check internal/vault/testdata/vault
```

It prints one line per problem, then a summary, and changes nothing:

```text
vault/people/abraham.md: spouse "sarah" does not list "abraham" as spouse
vault/people/lot.md: missing required property "sources"
vault: 214 notes, 2 problems
```

It prints problems sorted by note, and exits with 0 when there are no problems, 1 when
there are, and 2 when it cannot read the vault, such as a note without front matter.
Through `go run`, any failure makes `go run` itself exit with 1, after printing the
command's own code as `exit status 2`.

It reports:

- names that are not slugs, notes outside the six folders, and notes sharing a name
- missing required properties, unknown properties, properties stored in the wrong
  type of note, stored inverses, and an `instance_of` that does not match the folder
- spouses or siblings who do not list each other
- verse paragraphs that are not numbered from 1, or do not end with their own block
  ID
- links to a verse that an imported chapter does not have
- embeds, Markdown links, links to headings, links in text without display text, and
  tags

Unresolved links are not problems: a link to a note or chapter not yet imported is
allowed.

Run it after every import and after editing notes by hand, and fix every problem it
reports before the change is reviewed.

## Importing a chapter

The agent imports one chapter at a time. Given a chapter, such as Genesis 12, it
produces:

- the chapter note, with its verses, links and cross-references
- a note for every person, place, group, event and period the chapter involves, created
  or updated
- the chapter's report, at `agent/reports/<book>-<chapter>.md`

An entity is involved if a verse of the chapter mentions it, or it is an event or
period that covers one of the chapter's verses. Other notes change only when the import
requires it: a rename to add a qualifier, or the other half of a `spouse` or `sibling`.

### Sources

Every fact comes from one of these sources, and from nowhere else. The agent never adds
a fact from its own knowledge, even one it is sure of.

| Source                          | Kind          | Used for                                                                                          |
| ------------------------------- | ------------- | ------------------------------------------------------------------------------------------------- |
| Berean Standard Bible           | text          | the verse text of the chapter note                                                                |
| Theographic Bible Metadata      | primary       | people, places, groups, events and periods; their relationships and dates; the verses naming them |
| OpenBible.info Bible Geocoding  | primary       | where a place is today, its `coordinate_location` and how certain that is                         |
| OpenBible.info Cross References | primary       | cross-references, and their order by relevance                                                    |
| TIPNR                           | primary       | telling apart people and places that share a name; family relations; other names                  |
| Wikipedia                       | supplementary | checking an identification the primary sources leave unclear                                      |
| Wikidata                        | supplementary | the `wikidata` ID; checking an identification                                                     |

- A note's `sources` uses these names, exactly as `CREDITS.md` writes them.
- A supplementary source never overrides a primary one. If they disagree, that is a
  conflict for the report.
- Using a source not in this table is a change to these conventions and to
  `CREDITS.md`, which the user decides. The agent does not do it during an import.
- Verse text comes only from the Berean Standard Bible, never from memory or another
  translation.

### Fetching

The agent fetches what the chapter needs from the sources at import time: their
published files and APIs, at the links in `CREDITS.md`. Downloaded files go in `tmp/`,
which git ignores, and are not committed. Everything the site needs is written into the
vault, so building or viewing the site never contacts a source.

The verse text comes from <https://bereanbible.com/bsb.txt>, the translators' own file:
the whole Bible, one verse per line, with the reference and the text separated by a tab
(`Genesis 12:1<tab>Then the LORD said to Abram, …`). The file has no version number, so
each report records the date it was downloaded and its SHA-256 checksum, and a change in
the checksum shows the text was revised.

### Reusing existing notes

Before creating an annotation note, the agent looks for an existing note for the same
entity, in this order:

1. by source ID: a note whose `theographic_id`, `tipnr_id` or `wikidata` matches
2. by name: a note whose name or `aliases` include the entity's name

If a note matches by ID, the agent updates it: it adds facts and sources the note lacks
and brings it up to the current conventions. It never creates a second note for the
same entity.

If a note matches by name only and its IDs show a different entity, the two share a
name: the agent qualifies both (see [Qualifiers](#qualifiers)). If the agent cannot tell
whether a note is the same entity, it does not guess: it reports a conflict and leaves
the entity unlinked until the user decides.

### Links to content not yet imported

The agent writes a link even if its target does not exist yet, and never creates a
placeholder note for it. A cross-reference to an unimported chapter, or a `father` who
appears in no imported chapter, stays an unresolved link until that chapter is
imported.

### The report

Every import writes a report to `agent/reports/<book>-<chapter>.md`. It is committed
with the chapter, so the decisions taken remain on record. It has three sections, each
holding `None.` when empty.

```markdown
# Genesis 12

Imported 2026-12-11 from Theographic Bible Metadata, OpenBible.info Bible Geocoding,
OpenBible.info Cross References and TIPNR. Verse text from the Berean Standard Bible,
`bsb.txt` downloaded 2026-12-11, SHA-256 `2ac3af1d…`.

## Conflicts

### Where is Ai?

- Verse: Genesis 12:8
- OpenBible.info Bible Geocoding: …
- Wikipedia: …
- Decision: _undecided_

## Gaps

- `haran`, `coordinate_location`: no source identifies the site. Checked: OpenBible.info
  Bible Geocoding, Wikidata.

## Corrections

- `bethel`, `located_in`: imported `[[canaan]]`, corrected to `[[ephraim]]`. Reason: …
```

**Conflicts.** One entry for every disagreement between sources: the question, the
verses it concerns, and what each source says, with its value. The agent does not
choose between them: it leaves the disputed fact out of the notes and sets the decision
to `_undecided_`. The user writes the decision during review.

**Gaps.** One entry for every fact the chapter would need that no source states: the
note, the property, and the sources checked. The agent leaves the fact out.

**Corrections.** One entry for every value the user set during review, whether by
correcting a note or by deciding a conflict: the note, the property, the value imported,
the value accepted and why. This list is what later imports must respect.

### Review

An import is reviewed as one change. Before review, the agent runs `openbook check` and
fixes every problem it reports. It leaves everything it created and changed for the
chapter uncommitted, on its own branch if the user asks, and commits nothing
itself. The user reviews the diff with the report beside it, edits notes directly to
correct them, writes each decision, and records every correction in the report. The
user's commit accepts the chapter; only committed content is part of the vault.

### Re-running a chapter

A chapter can be imported again, to bring it up to date with the current conventions
and sources. A re-run:

- reads the chapter's report first, and keeps every value under Corrections and every
  decision under Conflicts
- also keeps the corrections recorded in other chapters' reports for any note it
  changes, found by searching `agent/reports/` for the note's name
- finds existing notes by their source IDs, so it creates no duplicates
- rewrites the report: decided conflicts and all corrections stay as they are, new
  conflicts are added as undecided, and gaps are listed afresh
- is reviewed as one change, like a first import

The same applies to any import that changes a note another chapter created: a
correction made in any review holds until the user changes it.
