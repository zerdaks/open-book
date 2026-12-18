# Design

## Context

`openbook site` writes every page from the vault alone: `internal/site` turns notes into
Markdown pages under `site/src/pages/`, and Astro builds them. Entry pages already live at
`/people/<name>/`, `/places/<name>/` and so on, so the folders exist but have no page of
their own. The home page, `index.md`, is written by `indexPage` and lists the chapters.

The graph in `internal/graph` already orders every event or period (`Timeline`: by date
where known, by `follows` otherwise), and the vault already stores `part_of` on events.

`openbook write` builds each note from the source records the decisions name; an entity
may name several Theographic records, as Babylon and Babel do. Theographic's people and
places each carry `verses`, the IDs of the verses that name them, and `verseCount`, its
length.

## Goals / Non-Goals

**Goals:**

- One page per kind of entry, at the folder its entries use, linked from the home page.
- An order for people and places that puts the most-named first, from a source, and does
  not change as chapters are imported.
- Lists that work without scripts.

**Non-Goals:**

- Changing the header, entry pages or chapter pages.
- Any weighted or invented measure of significance.
- Paging, searching or filtering the lists.
- Choosing which timeline bars to label; that stays with `add-timeline-layer`.

## Decisions

### `verse_count` is stored on people and places

A new property, `verse_count`, holds the number of distinct verses that name the entity
across the whole Bible, according to Theographic. `openbook write` computes it as the
union of the `verses` of every Theographic record the entity names, so an entity merged
from two records is not counted twice for a verse that names both. It is written only when
the entity has a Theographic record, and is credited by the `sources` already listed.

It is added to the property table in `agent/schemas/notes.md` ("none: Theographic's own
count") and to the checks in `internal/vault/check.go`, as a positive whole number on a
person or place.

Alternatives considered:

- **Counting the verses in the vault that link to the entity.** The graph already has
  these (`Appearances`), but they cover only imported chapters, which arrive in any
  order: with Genesis 11 alone, Terah outranks Abraham.
- **Reading Theographic when the site is built.** The site is built from the vault alone,
  and the vault must work in Obsidian on its own. Storing the number keeps both true.
- **Copying `verseCount` as is.** It cannot combine an entity made of several records.

### The lists are written by `internal/site`, like every other page

`Pages` adds five pages: `people/index.md`, `places/index.md`, `groups/index.md`,
`events/index.md` and `periods/index.md`, using `Page.astro`. Each is a Markdown list of
links, one entry a line, so it works without scripts and in the sitemap.

| List    | Order                                                            | Each line shows                       |
|---------|------------------------------------------------------------------|---------------------------------------|
| People  | `verse_count`, highest first; then by readable name              | name, "named in N verses"             |
| Places  | `verse_count`, highest first; then by readable name              | name, "named in N verses"             |
| Groups  | readable name                                                    | name                                  |
| Events  | `Timeline("event")`; an event with `part_of` under its larger one | date if known, name                   |
| Periods | `Timeline("period")`                                             | dates if known, name                  |

An entry without `verse_count` goes after those with one, by name. An event whose larger
event is not imported stays at its own place in the order. The people and places lists
open with one line crediting the counts to Theographic Bible Metadata and saying that
they cover the whole Bible; the events and periods lists open with "Traditional
chronology", as the timeline does. A list with no entries says so, as the home page does
when no chapters are imported.

One page per kind, however long: at Theographic's size, 3,068 people is a page of links
of a few hundred kilobytes, which needs no paging.

### Alphabetical order is a button, not a second page

People, places, events and periods lists carry one button that re-sorts the list by name
in the browser and back. Without scripts the button is hidden and the default order
stands. On the events list, sorting by name flattens the parts out of their larger
events. Alternative considered: a second page per list in alphabetical order, which
doubles the pages for a view few readers need.

### The home page links to the lists

`indexPage` adds a section below the chapters linking to the five lists by plural name:
People, Places, Groups, Events, Periods.

## Risks / Trade-offs

- **Theographic's records shape the counts.** It gives Jacob 2 verses and "Israel" 1,009,
  which covers both the patriarch and the nation. Jacob's note will be low in the list
  unless its decisions name both records, and then the count includes the nation. This
  is checked when Jacob is imported, and recorded as a decision either way.
- **Counts depend on how a record was split or merged** by Theographic, which the reader
  cannot see. The count is credited to Theographic, not presented as the site's own.
- **Notes imported before this change have no `verse_count`.** They sort last until
  their chapters are written again.

## Migration Plan

Write Genesis 11 again with `openbook write`, so that its 16 people and 5 places gain
`verse_count`, and review the diff: no other property should change.

## Open Questions

None for this change.
