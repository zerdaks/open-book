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
- Lists that stay usable at the size of the whole Bible: about 3,068 people, 1,300 places
  and 500 events.

**Non-Goals:**

- Changing the header, entry pages or chapter pages.
- Any weighted or invented measure of significance.
- Paging the lists, or searching across all of them at once.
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
`events/index.md` and `periods/index.md`, using a new layout, `List.astro`. Each is a
Markdown list of links, one entry a line, so it works without scripts and in the sitemap.

| List    | Order                                                            | Each line shows                       |
|---------|------------------------------------------------------------------|---------------------------------------|
| People  | `verse_count`, highest first; then by readable name              | name, verse count                     |
| Places  | `verse_count`, highest first; then by readable name              | name, verse count                     |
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
of a few hundred kilobytes. Paging was considered and rejected: it would break the filter
below and the browser's own find in page.

The events and periods lists are divided by century, by a heading such as "20th century
BC" before the first entry that starts in it; undated entries come last under
"Undated". A part stays under its larger event even when it starts in another century.

### Lists look like the rest of the site

The first sketch, plain bullets with "named in 277 verses" or a date in italics, left the
numbers and names ragged and out of line with the timeline. Instead:

- **No bullets.** Each entry is a row, its name in the colour of its kind, as on entry
  pages and in chapters.
- **People and places** show the bare count, such as "277", right-aligned in a muted
  column with tabular figures. The opening line already says what the numbers are, so
  no row repeats "named in … verses".
- **Events and periods** show the date in a muted column of fixed width on the left, as
  the timeline on entry pages does, so the names line up. A part is indented under its
  larger event.

`List.astro` wraps the list in `<article class="list" data-type="people">`, taking the
type from the address as `Entry.astro` does, so the stylesheet reuses the colours of each
kind. The Markdown stays plain: the count or date is emphasis (`_277_`, `_1921 BC_`),
which the stylesheet places in its column.

### A filter box finds an entry in a long list

`List.astro` holds a search box above the list. As the reader types, rows whose name does
not contain the text are hidden, ignoring case and accents. A matching part keeps its
larger events in view, so the nesting still makes sense, and a century or letter heading
with no row left is hidden. A message says when nothing matches. Without scripts the box
is hidden, and the whole list shows. The matching is a tested helper in `site/src/lib`;
the script only applies it.

Alternatives considered: a search across all lists, which needs an index of every entry
and belongs with a site-wide search if one is ever wanted; and letter links (A–Z) alone,
which do not help in a list ordered by count.

### Alphabetical order is a button, not a second page

People, places, events and periods lists carry one button that re-sorts the list by name
in the browser and back. Sorted by name, the list is divided by first letter, with a
heading for each, and the century headings are hidden. Without scripts the button is
hidden and the default order stands. On the events list, sorting by name flattens the
parts out of their larger events. The filter applies in either order. Alternative considered: a second page per list in alphabetical order, which
doubles the pages for a view few readers need.

### The home page links to the lists

`indexPage` ends with one sentence below the chapters, linking to the five lists with how
many entries each holds: "Browse 16 people, 5 places, 1 group, 20 events and 11
periods." A kind with one entry is named in the singular. Like the lists, the home page
has no margin notes, so on a narrow screen it takes their room.

Alternatives considered: a bold heading over a bulleted list, which did not match the
chapters; a row per list styled like the chapters, with its count in a chip, which
looked heavier than a set of links needs; coloured pills; and links in the site's
header, which crowd it on a phone.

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
