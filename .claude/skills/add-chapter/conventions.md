# Conventions

How to import a chapter into the Open Book vault, and what its notes contain. The `just`
recipes do everything that needs no judgement: they gather what the sources say, write
the notes and check them. This document covers the rest, which the agent decides and the
user reviews.

## Importing a chapter

The agent imports one chapter at a time. For Genesis 12, from the repository root:

1. `just fetch` downloads the sources into `tmp/sources/`. Skip it if they are there.
2. `just import genesis-12` writes the brief, `docs/briefs/genesis-12.yaml`: each verse's
   text, the names and cross-references the sources record in it, and the record of
   every entity involved.
3. Record the decisions in `docs/decisions/genesis-12.yaml` (see
   [The decisions file](#the-decisions-file)).
4. `just write genesis-12` writes the chapter's notes into the vault, and lists what the
   sources say that no decision covers. Decide each item, or report it as a conflict,
   and run it again until only conflicts are left. It also lists the family facts
   that only one source gives, to settle, and the facts left blank, for the report's gaps.
5. `just check` checks the whole vault. Fix every problem by correcting a decision.
6. Write the report, `docs/reports/genesis-12.md` (see [The report](#the-report)), and
   leave everything uncommitted for review.

The agent writes the decisions and the report, and never a note but a border's, which
`/add-borders` has it write once the chapter is imported. Every other note's facts come
from the sources below, through `just write`: the agent never adds one from its own
knowledge, even one it is sure of.

`just write` exits with 1 when it lists something, and with 2 when it could not run; it
then changes nothing. `just check` exits with 1 on any problem. Each command's own
documentation, in `cmd/<recipe>/main.go`, describes it.

### Sources

| Source                          | Kind          | Used for                                                                                                              |
| ------------------------------- | ------------- | --------------------------------------------------------------------------------------------------------------------- |
| Berean Standard Bible           | text          | the verse text of the chapter note                                                                                    |
| Theographic Bible Metadata      | primary       | people, places, groups, events and periods; their relationships and dates; the verses naming them                     |
| OpenBible.info Bible Geocoding  | primary       | where a place is today, its `coordinate_location` and how certain that is                                             |
| OpenBible.info Cross References | primary       | cross-references, and their scores                                                                                    |
| TIPNR                           | primary       | telling apart people and places that share a name; family relations; other names                                      |
| Wikipedia                       | supplementary | checking an identification the primary sources leave unclear; what it says about a conflict; events Theographic lacks |
| Wikidata                        | supplementary | the `wikidata` ID; checking an identification                                                                         |

- A supplementary source never overrides a primary one. If they disagree, that is a
  conflict for the report.
- Using a source not in this table is a change to this document and to `CREDITS.md`,
  which the user decides. The agent does not do it during an import.

## The decisions file

`docs/decisions/<book>-<chapter>.yaml` holds the chapter's decisions, in the form of
[internal/decision/decisions.schema.yaml](../../../internal/decision/decisions.schema.yaml), which says what each field
holds and which `just write` checks. Every imported chapter has one, empty if the
chapter names nobody.

**Entities**

- If another chapter's file already has an entity, refer to it by its readable name, and
  correct it there.
- Give every ID the sources have for the entity, except what their links give. For a
  place, `just write` follows Theographic's record to OpenBible.info, and OpenBible.info's
  to TIPNR and Wikidata. Give `openbible`, `tipnr_id` or `wikidata` only where the links give
  none, several, or a wrong one, and report each override under Settled. `just write`
  lists each one a decision repeats or overrides.
- A period is a Theographic event that other events are part of, and that names a
  stretch of time rather than something that happened.
- Name the entities that others refer to, such as a father or a birthplace, even if the
  chapter does not mention them. The link is then written, unresolved until a chapter
  that mentions them is imported, and no note is created for them yet.

**`choose`** settles a property when the sources disagree, are uncertain, or give a value
that is wrong for it, such as Lot's daughters, whom TIPNR lists as his partners.

**`links`**: where a word is linked once in a verse and is not a name, or not this one,
elsewhere in it, leave that use plain.

**`skip`** a source's ID in the verses where the source is wrong or the translation uses
no name, and everywhere for what never has a note, such as God or an unnamed wife. Do
not skip an entity because its chapter is not imported yet: name it.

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
such as `Abraham` rather than `Abram`.

A name is shared when TIPNR gives it to another entity anywhere in the Bible, whatever
its kind: the brief lists them under the record, as `shares_name_with`. An entity
with a shared name gets a qualifier in brackets on its first import, even if the others
are not imported yet: the shortest description that tells it apart. Prefer, in order: a
relation, a role, a type, a place.

- `Zechariah (son of Jehoiada)` and `Zechariah (prophet)`
- `Asshur (son of Shem)` and `Asshur (city)`
- `Noah (son of Lamech)`, though the other Noah, a daughter of Zelophehad, comes later

No entity keeps the bare name once it is shared, however well known it is. A note is
never renamed. If its name turns out wrong, such as after a corrected identification,
`just write` stops; the user renames the note in Obsidian, which updates every link to
it, and the decisions are then changed to match.

### Ambiguous names

Two sources' records are the same entity only if their facts and verses agree. If the
brief leaves it unclear who a name refers to, the supplementary sources can settle it:
list it in the report under Lookups. If they do not, or two primary sources identify
different people, leave the name out of `links` and report a conflict.

### Conflicts and gaps

Everything the sources do not simply agree on goes in the report:

- **The user decides a conflict**: the sources disagree with each other or with the Bible
  text, or one marks a value as uncertain. Leave the fact undecided, so that `just write`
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

Give a `certainty` when an identification is uncertain, such as a disputed modern
location, or when the user settled a disagreement between sources. When a source makes
a place another name for a different one, as TIPNR makes Shinar another name for
Babylon, give `said_to_be_the_same_as` with that place in place of a `certainty`.

### Wikidata

Give the `wikidata` ID of the item for the entity itself, if there is one, after checking
that the item describes the same entity. The Wikidata IDs of a modern site in the brief
are often not the ancient place's own item, and a place's linked one can also be the
modern town's: Haran's links give Harran, Q199547, not Carrhae, Q3660711.

### Events Theographic lacks

Theographic records only the events it chose for its timeline. When the chapter describes
something happening that no Theographic event covers, add it as an event if Wikipedia has
an article about that happening; if not, leave it out. The article decides what counts,
not the agent.

- Name the event as the article is titled, and give it `wikipedia`, `verses` and
  `wikidata`, in the form of [decisions.schema.yaml](../../../internal/decision/decisions.schema.yaml). Check the
  passage against the Berean Standard Bible. Genesis 15:7–21 has no Theographic event;
  Wikipedia's "Covenant of the pieces" covers it.
- If a Theographic event already covers the happening, give it the article's `wikidata`
  instead of adding a second event.
- Decide the event in the first chapter of its passage that is imported; `just write`
  writes it from every chapter the passage touches. It has no date, participants or
  location, since only Theographic gives those.
- List each one in the report under Events from Wikipedia.

## The report

Every import writes a report to `docs/reports/<book>-<chapter>.md`, in the form below,
committed with the chapter, so the reasons for its decisions remain on record. It is the
agent's only prose for a chapter. `/add-borders` writes no report: it logs each border,
with any doubts, in `docs/borders.md`.

Show the user each conflict in the same form, up to what wiki says. The user can overrule
anything the agent settled.

A section with nothing in it holds "None.".

```markdown
# <Chapter>

Imported <date> from <sources>. Verse text from the <translation>.

## Conflicts

### <number>. <verse>

> <the passage, with the word in bold>

<What is open, and a question.>

- **A:** <choice> ← my pick
- **B:** <choice>

**Wiki:** <what it says, with links>

**Sources:** <what each source says>

**Decision:** <the user's answer, or _undecided_>

## Settled

- <note or name>, <property or verse>: <what differs>. <What the agent chose, and why.>

## Gaps

- <note>, <property>: no source states it. Checked: <sources>.

## Lookups

- <note>, <verse>: settled by <link to the page>.

## Events from Wikipedia

- <event>, <passage>: [<article title>](<link to the article>).

## Corrections

- <note>, <property>: was <old>, now <new>. Reason: <why>.
```

## Review

An import is reviewed as one change: the notes, the decisions file and the report
together, uncommitted, or on a branch if the user asks. The agent commits nothing itself.

A correction is a changed decision, never an edit to a note's properties or verses, which
the next `just write` would undo. Only a border note is corrected in the note itself. The
user corrects the decisions file, or asks the agent to, runs `just write` again, and the
report records the correction or the conflict's decision with its reason. The user's
commit accepts the chapter; only committed content is part of the vault.

## Importing a chapter again

Import a chapter again to bring it up to date with the sources or this document. Start
from its decisions file and report, not from nothing: every decision in them stays as it
is, corrections above all, until the user changes it. `just write` finds each note by
its source IDs, so it makes no duplicates, and lists what is new in the sources. Decide
that, list the gaps afresh, and add new conflicts to the report. It is reviewed as one
change, like a first import.

## The notes

`just write` writes the notes, except border notes, which the agent writes, and
`just check` enforces their form. Each note type has a JSON Schema in
[internal/model](../../../internal/model), such as `person.schema.yaml`, that lists every
property its notes can have, with its Wikidata property; `just check` validates each
note against it. These notes show one of each type but a border:

- chapter: [genesis-11](../../../vault/bible/genesis/genesis-11.md)
- person: [abraham](../../../vault/people/abraham.md)
- place: [haran-city](../../../vault/places/haran-city.md)
- group: [chaldeans](../../../vault/groups/chaldeans.md)
- event: [tower-of-babel](../../../vault/events/tower-of-babel.md)
- period: [lifetime-of-abraham](../../../vault/periods/lifetime-of-abraham.md)

Only chapter notes have text after their front matter.
