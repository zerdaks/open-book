# Proposal

> Status: planned, after `add-map-layer`.

## Why

The site should only draw what the build hands it, and work out nothing itself. Two
pages still work things out in the reader's browser or from their own address, and
the events list files an undated event under a year it borrowed.

## What Changes

1. **Verse IDs come from the build.** Today a chapter page arrives without verse IDs,
   and a script gives each verse its ID, such as "v12", after the page loads, then jumps
   to the linked verse again. The build writes each verse's ID at the end of its line
   (`**12** And as people journeyed… {#v12}`), so a link to Genesis 11:12 lands on the
   verse without scripts. The script goes. The Markdown stays plain, with no HTML.
2. **Each page's type comes from the build.** Today an entry or list page cuts its type,
   such as "places", out of its own address, for its colour and its link back to its
   list. The build writes `type: "places"` into the page's front matter, and the
   layouts read it. Nothing changes for the reader.
3. **Undated events stop borrowing years.** Today an undated event takes the year of a
   neighbouring event and is filed under that century. Instead, dated events are sorted
   by date, an undated event goes right after the event it follows, and an undated event
   that follows nothing goes under "Undated", at the end. Every event in the vault has a
   date today, so the site does not change yet. One case moves: an undated event that
   follows nothing, but that a dated event follows, no longer sits just before that
   event; it goes under "Undated".

Out of scope: the `<mark>` HTML the build writes around highlights, and the A–Z order
the list script builds in the browser.

## Capabilities

None: this change sets `skip_specs: true`.

## Impact

- `internal/site/site.go`: verse IDs; `{` and `}` escaped in text.
- `internal/site/entry.go`, `internal/site/lists.go`: `type` in front matter.
- `internal/graph/graph.go`, `internal/site/lists.go`: event order and "Undated".
- `site/astro.config.mjs`: Markdown attributes turned on.
- `site/src/layouts/Entry.astro`, `site/src/layouts/List.astro`: read `type`.
- Removed: `site/src/scripts/verses.ts`, `site/src/lib/verse.ts`,
  `site/src/lib/verse.test.ts`.
