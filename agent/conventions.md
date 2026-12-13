# Conventions

How to import a chapter into the Open Book vault, and what its notes contain. The
`openbook` command does everything that needs no judgement: it gathers what the sources
say, writes the notes and checks them. This document covers the rest, which the agent
decides and the user reviews. It carries out the `vault-model` and `chapter-import`
specs in `openspec/changes/establish-open-book/specs/`.

## Importing a chapter

The agent imports one chapter at a time. For Genesis 12, from the repository root:

1. `just fetch` downloads the sources into `tmp/sources/`. Skip it if they are there.
2. `just import genesis-12` writes the brief, `tmp/briefs/genesis-12.md`: each verse's
   text, the names and cross-references the sources record in it, and the record of
   every entity involved.
3. Record the decisions in `agent/decisions/genesis-12.yaml` (see
   [The decisions file](#the-decisions-file)).
4. `just write genesis-12` writes the chapter's notes into the vault, and lists what the
   sources say that no decision covers. Decide each item, or report it as a conflict,
   and run it again until only conflicts are left.
5. `just check` checks the whole vault. Fix every problem by correcting a decision.
6. Write the report, `agent/reports/genesis-12.md` (see [The report](#the-report)), and
   leave everything uncommitted for review.

The agent writes the decisions and the report, and never a note. Every fact comes from
the sources below, through `openbook write`: the agent never adds one from its own
knowledge, even one it is sure of.

`openbook write` and `openbook check` exit with 1 when they list something, and with 2
when they could not run; `write` then changes nothing. The `openbook` command's own
documentation, in `cmd/openbook/main.go`, describes each subcommand.

### Sources

| Source                          | Kind          | Used for                                                                                          |
| ------------------------------- | ------------- | ------------------------------------------------------------------------------------------------- |
| Berean Standard Bible           | text          | the verse text of the chapter note                                                                |
| Theographic Bible Metadata      | primary       | people, places, groups, events and periods; their relationships and dates; the verses naming them |
| OpenBible.info Bible Geocoding  | primary       | where a place is today, its `coordinate_location` and how certain that is                         |
| OpenBible.info Cross References | primary       | cross-references, and their scores                                                                |
| TIPNR                           | primary       | telling apart people and places that share a name; family relations; other names                  |
| Wikipedia                       | supplementary | checking an identification the primary sources leave unclear; what it says about a conflict       |
| Wikidata                        | supplementary | the `wikidata` ID; checking an identification                                                     |

- A supplementary source never overrides a primary one. If they disagree, that is a
  conflict for the report.
- Using a source not in this table is a change to this document and to `CREDITS.md`,
  which the user decides. The agent does not do it during an import.

## The decisions file

`agent/decisions/<book>-<chapter>.yaml` holds the chapter's decisions. Every
imported chapter has one, empty if the chapter names nobody.

```yaml
people:
  Abraham: # the note's readable name
    theographic: reccdFYIq50NyxNej # the entity's ID in each source, from the brief
    tipnr: Abraham@Gen.11.26-1Pe
    wikidata: Q9181
  Lot:
    theographic: recH5aFqTzpwfDSRi
    tipnr: Lot@Gen.11.27-2Pe
    choose: # which of the sources' values to write
      spouse: [] # none of them
places:
  Haran (city):
    theographic: recyuzIRhPm1IFEu0
    tipnr: Haran@Gen.11.31-Act
    openbible: a6d9af3
  Bethel:
    theographic: recJK76HLZSOzxTWW
    tipnr: Bethel@Gen.12.8-Zec
    openbible: a64f355
    site: me58522 # one of the candidate sites
    certainty: probable
groups:
  Canaanites:
    tipnr: Canaan@Gen.10.18-Act
events:
  Abraham enters Canaan:
    theographic: rechJv1ksZ00ye38i
periods:
  Sojourn in Canaan and Egypt:
    theographic: recc78JIsfuTy7cNu
verses:
  4: # the names to link, in the verse's order
    - Abram: Abraham
    - Lot: Lot
    - Abram: Abraham
    - Haran: Haran (city)
  6:
    - Abram: Abraham
    - Canaanites: Canaanites
skip: # IDs in the sources not to follow
  reccZB8SVU5bEMcgo: everywhere # God
  recOdl9oB4UWmbiqP: [15] # the Pharaoh of the Exodus, not this one
```

**Entities** are listed under their type by readable name.

- An entity is decided once for the whole vault. Before adding one, search
  `agent/decisions/` for its IDs and names. If another chapter's file has it, refer to it
  by its readable name, and correct it there.
- `theographic` is Theographic's record ID, which starts with `rec`; the brief shows it
  in brackets. `tipnr` is TIPNR's unique name and `openbible` is OpenBible.info's ID for
  the place. Give every ID the sources have for the entity, and at least one of the
  first two. If Theographic has several records of one entity, list them, the main one
  first: `theographic: [recpqKANUDcRgN4HU, recO7At5WvGRe0Xsu]` for Babylon and Babel.
- TIPNR lists a people under its land or ancestor, with the same ID, so a group can share
  its `tipnr` with a place or a person. A group it gives only as someone's tribe has the
  tribe's name as its `tipnr`, such as `Tribe of Levi`.
- A period is a Theographic event that other events are part of, and that names a
  stretch of time rather than something that happened.
- Name the entities that others refer to, such as a father or a birthplace, even if the
  chapter does not mention them. The link is then written, unresolved until a chapter
  that mentions them is imported, and no note is created for them yet.

**`choose`** settles a property when the sources disagree, are uncertain, or give a value
that is wrong for it, such as Lot's daughters, whom TIPNR lists as his partners. It lists
readable names among those the sources give, or is `[]` to leave the property out. It
cannot add a value.

**`verses`** lists each verse's links, in order. Each is the translation's own words, then
the entity's readable name. Where a word is linked once in a verse and is not a name, or
not this one, elsewhere in it, `- Israel: ~` leaves that use plain.

**`skip`** lists IDs in the brief that are not to be followed: in the verses given, where
a source is wrong or the translation uses no name, or `everywhere`, for what never has a
note, such as God or an unnamed wife. Do not skip an entity because its chapter is not
imported yet: name it.

## Judgements

### What to link

Link each mention of a person, place or group by name, every time it occurs. Pronouns and
descriptions, such as "his wife", are not linked, and a possessive's ending stays outside
the link: `Abram`, not `Abram’s`.

TIPNR's forms follow the ESV and Theographic's verses the KJV, so find the Berean Standard
Bible's own word: TIPNR's "Negeb" is its "Negev". Where it has a pronoun instead of the
name, skip the ID in that verse.

### God, Jesus and divine titles

These rules hold in every book, whichever chapters have been imported:

- **God and the Holy Spirit are not linked**, and have no note: "the LORD", "God",
  "the Lord God", "the Spirit of God", "the Holy Spirit" and every other name or title
  for them stay plain text.
- **Jesus is a person** and is linked like one, by name only: "Jesus", "Jesus Christ" and
  "Christ" link to `Jesus`.
- **Titles that can refer to God or to Jesus are never linked**: "the Lord", "the Son",
  "the Lamb", "the Word" and the like. Deciding whom a title means is interpretation,
  which no source states.

For example, "the Lord Jesus Christ" becomes `the Lord [[jesus|Jesus Christ]]`.

### Names and qualifiers

An entity's readable name is its common name: the one most English readers know it by,
such as `Abraham` rather than `Abram`. It must be a name the sources use, the Berean
Standard Bible's included. The note's name is its slug, such as
`zechariah-son-of-jehoiada`, and is unique across the whole vault, because Obsidian
resolves a link by name alone.

When two entities share a name, both get a qualifier in brackets: the shortest
description that tells them apart. Prefer, in order: a relation, a role, a type, a place.

- `Zechariah (son of Jehoiada)` and `Zechariah (prophet)`
- `Asshur (son of Shem)` and `Asshur (city)`

No entity keeps the bare name once it is shared. When a second one arrives, rename the
first in the file that decides it, and in every file whose `verses` use it. The next
`openbook write` renames the note and lists the chapters that still link to its old name:
write each of those again.

### Ambiguous names

Two sources' records are the same entity only if their facts and verses agree. If the
brief leaves it unclear who a name refers to, the supplementary sources can settle it:
list it in the report under Lookups. If they do not, or two primary sources identify
different people, leave the name out of `verses` and report a conflict.

### Conflicts and gaps

Everything the sources do not simply agree on goes in the report:

- **The user decides a conflict**: the sources disagree with each other or with the Bible
  text, or one marks a value as uncertain. Leave the fact undecided, so that `openbook write`
  leaves it out of the notes and goes on listing it. If the notes hold it all the same, the
  report says so. Check Wikipedia and report what it says, with a link: it informs the
  decision and never settles it.
- **The agent settles the rest**, and reports each under Settled: the passage itself makes the
  answer plain, one source gives a value that another's record of the same property lacks, a
  source's label is not followed, or a place has several candidate sites. For a site, name
  OpenBible.info's most likely one as `site`, and give a `certainty` if it is not certain.
- **A gap** is a fact the chapter would need that no source states, including a name in the
  text that no source records. Leave it out.

Differences only in spelling are not reported.

### Certainty

Give `certainty: probable` or `certainty: possible` when an identification is uncertain,
such as a disputed modern location, or when the user settled a disagreement between
sources. Leave it out when the identification is certain.

### Wikidata

Give the `wikidata` ID of the item for the entity itself, if there is one, after checking
that the item describes the same entity. The Wikidata IDs in the brief are those of modern
sites, which are often not the ancient place's own item.

## The report

Every import writes a report to `agent/reports/<book>-<chapter>.md`, committed with the
chapter, so the reasons for its decisions remain on record. It is the agent's only prose.
The download date and checksum come from `tmp/sources/manifest.json`. Each section holds
`None.` when empty.

```markdown
# Genesis 12

Imported 2026-12-11 from Theographic Bible Metadata, OpenBible.info Bible Geocoding,
OpenBible.info Cross References and TIPNR. Verse text from the Berean Standard Bible,
`bsb.txt` downloaded 2026-12-11, SHA-256 `2ac3af1d…`.

## Conflicts

### 1. Genesis 11:12

> When Arphaxad was 35 years old, he became the father of **Shelah**.

Luke 3:36 puts another man, Cainan, between them. Who should Shelah's page give as his father?

- **A:** nobody, leave it blank ← my pick
- **B:** Cainan

**Wiki:** the Hebrew text of Genesis says Arphaxad. The ancient Greek translation and Luke say
Cainan. ([Selah](https://en.wikipedia.org/wiki/Selah_(biblical_figure)), [Cainan](https://en.wikipedia.org/wiki/Cainan))

**Sources:** Theographic and TIPNR give Cainan.

**Decision:** _undecided_

## Settled

- Canaan, Genesis 11:31: Theographic lists the man as well as the land, TIPNR only the land.
  Linked the land: the verse says "the land of Canaan".

## Gaps

- `haran-city`, `located_in`: no source states it. Checked: Theographic Bible Metadata,
  Wikidata.

## Lookups

- `nahor-son-of-serug`, Genesis 11:22: settled by [Wikidata](https://www.wikidata.org/wiki/Q888890).

## Corrections

- `bethel`, `coordinate_location`: the site was Beitin, corrected to Al Bira. Reason: …
```

- **Conflicts** has one entry per disagreement, in the form above: the passage with the word
  in bold, a question, the choices with the agent's pick, what wiki says, what each source
  says, and the user's decision once there is one. Show it to the user in the same form, up
  to what wiki says.
- **Settled** has one entry per difference the agent settled: what differs, what it chose and
  why. The user can overrule any of them.
- **Gaps** has one entry per missing fact: the note, the property and the sources checked.
- **Lookups** has one entry per name a supplementary source settled: the note, the verse and
  a link to the page.
- **Corrections** has one entry per decision the user changed in review: what it was, what
  it is now, and why.

## Review

An import is reviewed as one change: the notes, the decisions file and the report
together, uncommitted, or on a branch if the user asks. The agent commits nothing itself.

A correction is a changed decision, never an edit to a note's properties or verses, which
the next `openbook write` would undo. The user corrects the decisions file, or asks the
agent to, runs `openbook write` again, and the report records the correction or the
conflict's decision with its reason. The user's commit accepts the chapter; only committed
content is part of the vault.

## Importing a chapter again

Import a chapter again to bring it up to date with the sources or this document. Start
from its decisions file and report, not from nothing: every decision in them stays as it
is, corrections above all, until the user changes it. `openbook write` finds each note by
its source IDs, so it makes no duplicates, and lists what is new in the sources. Decide
that, list the gaps afresh, and add new conflicts to the report. It is reviewed as one
change, like a first import.

## The notes

`openbook write` writes the notes and `openbook check` enforces their form, so this is
for reading them. The example notes in `internal/vault/testdata/vault/` show one of each
type.

- The vault holds only published reference content and Obsidian's settings: no personal
  notes, drafts or scratch files. A chapter is at `vault/bible/<book>/<book>-<chapter>.md`,
  and an annotation in the folder for its type: `people/`, `places/`, `groups/`, `events/`
  or `periods/`. Cross-references have no notes: each chapter lists those that start from
  it, highest score first, with the score in brackets: `[[hebrews-11#^v8|Hebrews 11:8]] (24)`.
  The score is OpenBible.info's, from its visitors' votes. None is left out for its score,
  even a negative one.
- The text after an annotation note's front matter is for the user's own curated prose.
  `openbook write` keeps it, and it is the only part of a note edited by hand. Its links
  are wikilinks with display text, such as `[[abraham|Abraham]]`.
- A journey is an event, and each of its legs is an event that is `part_of` it and
  `follows` the leg before.

### Properties

Properties are named after Wikidata properties: the English label, lowercase, with spaces
replaced by underscores. Where Wikidata's label is long or split across several
properties, we use one short name and record which Wikidata properties it stands for.

A note uses only the properties below. Every note has `aliases`, and every annotation note
has `instance_of` and `sources`; the rest are recorded when a source states them.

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
| `chronology`          | person, event, period | `traditional`                                   | [P459](https://www.wikidata.org/wiki/Property:P459) determination method or standard                                                                                                     |                                       |
| `sources`             | annotation notes      | source names                                    | [P248](https://www.wikidata.org/wiki/Property:P248) stated in                                                                                                                            |                                       |
| `certainty`           | annotation notes      | `probable` or `possible`                        | [P1480](https://www.wikidata.org/wiki/Property:P1480) sourcing circumstances                                                                                                             |                                       |
| `wikidata`            | annotation notes      | an item ID, such as `Q9181`                     | none: the item itself                                                                                                                                                                    |                                       |
| `theographic_id`      | annotation notes      | the entity's ID in Theographic Bible Metadata   | none: a source's own ID                                                                                                                                                                  |                                       |
| `tipnr_id`            | person, place         | the entity's unique name in TIPNR               | none: a source's own ID                                                                                                                                                                  |                                       |

- Each relationship is stored in one note only: the smaller or later entity names the
  larger or earlier one, and the site derives the inverse. `spouse` and `sibling` are the
  exceptions: both people's notes record them, and must agree.
- A property that can have several values is always a list, even with one entry.
- A date is a year as a whole number, with years BC negative and no year 0: 2091 BC is
  `-2091`. An event or a period has a `point_in_time`, or a `start_time` and `end_time`,
  never both.
- Every note with a date has `chronology: traditional`, and no other note has it: the dates
  are Theographic's, which follow a traditional chronology that is widely disputed.
- `member_of` is used for tribes and nations too. Wikidata would use
  [P172](https://www.wikidata.org/wiki/Property:P172) ethnic group for those, but one
  property keeps a person's groups in one place.
