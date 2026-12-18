# Design

## Context

See proposal.md for why. The place map today:

- `internal/site` writes each place page's front matter with what its map needs
  (`coordinates`, `kind`, `certainty`), and `Entry.astro` adds the map dialog to a page
  with coordinates.
- `site/src/pages/places.json.ts` serves every place with a page, plus the hand-made
  `landmarks.json`, as `{name, kind, coordinates, href}`. Every map loads it.
- `site/src/scripts/map.ts` loads MapLibre and the list only when the reader opens the
  map. Where names would overlap, the open place shows first, then water, then towns,
  then regions.
- The first stage (pull request 17) added the larger dialog, the scale, the Modern button
  and the recentre button.

What the vault holds: a place's `certainty` is `probable` or `possible`, or absent when
the location is known. In Genesis 11, Ur and Shinar are `probable` and none is
`possible`. Every imported place has a `verse_count`, and the 38 landmarks have none.

## Goals / Non-Goals

**Goals:**

- Show which places' locations are only possible.
- Let the most named places show when names compete for room.

**Non-Goals:**

- The proposal's later stages: the Jordan, event maps, journeys and relief are not yet
  decided, and this design covers none of them.
- Changing the site's spec. The change skips specs, and the requirement "A place's map"
  in `establish-open-book` stays as written.

## Decisions

### The places list carries certainty and verse count

`internal/site` writes `verse_count` in a place page's front matter, beside the
`certainty` it already writes, and `places.json` passes both on with each place. The map
needs nothing else, and landmarks have neither.

### A possible place is a ring, explained when one shows

A place whose `certainty` is `possible` is drawn as a ring, and every other place as a
dot, as now. A one-line legend, a ring and "possible location", appears beside the scale
while a ring is on screen, and is hidden otherwise.

Alternatives considered:

- **A fainter dot.** It reads as "less important", not "less certain".
- **A legend always shown**, of every symbol. It is permanent clutter on the many maps
  with no ring.

### Names are ranked by verse count

Where names would overlap, the open place still shows first. Among the rest, the place
named in more verses shows, and the other is hidden until the reader zooms in. A place
named in 100 verses or more also gets a larger name. A landmark counts as named in 50
verses until its chapter is imported and it gets a page with its own count.

Alternatives considered:

- **The current order**, water, then towns, then regions, which ignores how often
  places are named.
- **Copying the landmarks' counts from Theographic by hand.** It makes a second copy of
  data the importer writes anyway when their chapters are imported.

## Risks / Trade-offs

- **Landmarks rank by a stand-in**, so Jerusalem ranks below Babylon until imported →
  The stand-in is high enough to keep landmarks above minor places, and the gap closes
  with each import.
- **No place is `possible` yet**, so the ring can't be seen on the real vault → It is
  checked on the fixture vault, with a place set to `possible`.
- **Water and regions lose their fixed priority** → Water and regions have verse counts
  too, and the open place still comes first.

## Migration Plan

Re-run `openbook site`. No vault notes change. The stage can be reverted alone.
