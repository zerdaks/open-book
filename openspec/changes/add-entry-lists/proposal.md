# Proposal

## Why

`establish-open-book` gives every person, place, group, event and period a page, but no
page lists them. `/people/` has a folder for each person and no index, so a reader
reaches Peleg only by following a link to him.

A plain list leaves the reader to find Jesus and David among thousands of names. A
weighted score of "significance" would be the site's own judgment presented as a
calculation, and would change as chapters are imported in any order: with only
Genesis 11 imported, Terah is named in more verses than Abraham. Theographic already
counts the verses that name each person and place across the whole Bible, and that one
sourced number puts the expected names first: Jesus 1,831, Israel 1,009, David 896,
Moses 774; Jerusalem 754, Egypt 564, Babylon 255.

## What Changes

- **A list page for each kind of entry**, at the folder its entries already use
  (`/people/`, `/places/`, `/events/`, `/periods/`, `/groups/`), and linked from the
  home page below the chapters:

  | Kind    | Default order                                  | Other order  |
  |---------|------------------------------------------------|--------------|
  | People  | named in most verses                           | alphabetical |
  | Places  | named in most verses                           | alphabetical |
  | Events  | by date, with parts folded under larger events | alphabetical |
  | Periods | by date                                        | alphabetical |
  | Groups  | alphabetical                                   | none         |

- **The verse count is shown beside each person and place**, such as "named in 896
  verses", and credited to Theographic, as cross-reference scores are credited to their
  source.
- **Dates in the lists are labelled as traditional chronology**, like every other date.

Left out:

- **A weighted ranking**, which would have no source behind its weights. Calling someone
  significant is an attributed claim, which is closer to `add-interpretive-layer`.
- **Ranking events by the verses they span**, which measures the length of a passage
  rather than its weight: Job's Trial (1,070 verses) would outrank the Crucifixion.
- **Ordering groups**: Theographic has only 23, and links "Nation of Israel" to just 12
  verses.

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`.

### New Capabilities

- `entry-lists`: the pages that list people, places, groups, events and periods, their
  orders and what each row shows.

### Modified Capabilities

- `vault-model`: people and places store their verse count from Theographic.
- `chapter-import`: the verse count is imported with the rest of a person's or place's
  properties.
- `reading-site`: the home page links to the lists.

## Impact

- The importer already reads Theographic's people and places, but not their `verseCount`,
  so it keeps nothing of it.
- The vault already stores the larger event an event is part of (`part_of`, from
  Theographic's `partOf`), such as the days of Holy Week within it.
- Theographic counts "Israel" as one person across Jacob and the nation, so its count
  needs checking before the people list relies on it.
- The lists hold only what has been imported, so they grow chapter by chapter; the verse
  counts do not, since they cover the whole Bible.
- The site's header and each entry page are unchanged.
- `add-timeline-layer` may use the verse count to choose which bars to label when space
  is short; that is its decision, not this change's.
