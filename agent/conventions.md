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

Verse text is the chosen translation's, word for word. The translation is not yet
chosen, so no verse text is committed until it is.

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
  - STEPBible TIPNR
wikidata: Q9181
---
```

### Properties

Properties are named after Wikidata properties: the English label, lowercase, with
spaces replaced by underscores, such as `instance_of`, `time_period` and `start_time`.
Where Wikidata's label is long or split across several properties, we use one short
name, such as `located_in`. Every annotation note states its type in `instance_of`: one
of `person`, `place`, `group`, `event` or `period`.

### Storing each relationship once

Each relationship is stored in exactly one note: the smaller or later entity names the
larger or earlier one.

| Note type | Stores                                                                     |
| --------- | -------------------------------------------------------------------------- |
| person    | `father`, `mother`, `member_of`                                            |
| group     | `part_of`                                                                  |
| place     | `located_in`                                                               |
| event     | `participant`, `location`, `time_period`, `part_of`, `follows`, its verses |
| period    | `follows`                                                                  |

The inverse is never stored: no children, siblings, members, an entity's events or
`followed_by`. Obsidian's backlinks show them unlabelled, and the site derives them.

The exception is `spouse`. Marriage is symmetric, so `spouse` is recorded in both
people's notes, and the two must agree: if Abraham's note lists `spouse: [[sarah]]`,
Sarah's lists `spouse: [[abraham]]`.

### Journeys

A journey is an event note. Each leg of it is its own event note, with `part_of`
linking to the journey and `follows` linking to the previous leg. The first leg has no
`follows`.

### Dates

Events and periods record time with `point_in_time` for a single moment, or
`start_time` and `end_time` for a span, never both.

### Sources

Every annotation note lists the sources its facts came from in `sources`, by the names
used in `CREDITS.md`. Where the sources disagree, or an identification is uncertain,
such as a disputed modern location, the note records a `certainty` of `probable` or
`possible`; it is left out when the identification is certain. Where a matching
Wikidata item exists, the note records its ID in `wikidata`.
