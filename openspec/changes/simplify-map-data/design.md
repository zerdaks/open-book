# Design

## Context

See proposal.md for why. Today:

- `openbook site` writes each place page's front matter in `internal/site/entry.go`:
  `coordinates`, `kind` (one type picked from `place_type` by `kind()`, settlement first,
  then region, skipping "special"), `certainty`, `verse_count` and, for a region,
  `outlines`.
- `site/src/pages/places.json.ts` reads those pages back, and `places()` in
  `site/src/lib/places.ts` trims each title's qualifier, collapses every kind but region
  to "town" and adds the landmarks of `site/src/data/landmarks.json` that have no page.
- `site/src/scripts/map.ts` finds its own place in `places.json` by matching the page
  address, opens at `zoom()` or at `outlineBounds()` of the outlines it reads from the
  dialog's `data-outlines`, and ranks names by `verseCount`, with 50 for a landmark.
- `site/src/layouts/Entry.astro` shows the type and certainty words in the map's bar,
  and builds the borders legend from `outlines`.

OpenBible.info has 38 place types; settlement (922 places), region (187) and special
(176) lead.

## Goals / Non-Goals

**Goals:**

- One source for each map fact: the build writes it once, into `places.json`.
- The map only draws: it decides nothing about names, kinds, ranks or views.
- A place's look follows its type.

**Non-Goals:**

- Maps for events, or drawing a region's borders on other places' maps.
- Any change to the place notes or `notes.yaml`.

## Decisions

**`places.json` holds everything a map uses.** `internal/site` returns it beside the
pages, and `openbook site` writes it to `site/public/places.json`, which Astro serves
as is. One entry per place with coordinates:

| Field         | Holds                                                             |
| ------------- | ----------------------------------------------------------------- |
| `name`        | the title without its qualifier: "Haran", not "Haran (city)"      |
| `coordinates` | latitude and longitude                                            |
| `href`        | the page address, which the map matches to find itself            |
| `kind`        | `settlement`, `water`, `landform`, `structure`, `region`, `other` |
| `certainty`   | `probable` or `possible`, when not known                          |
| `verseCount`  | how many verses name it                                           |
| `view`        | how its own map opens: `{zoom}` or `{bounds}`                     |
| `outlines`    | a region's border outlines, as today's `data-outlines`            |

A place page's front matter keeps `title`, `description`, the type and certainty words
for the map's bar, and whether it has coordinates, which shows "View map". Splitting
the facts between page and list was rejected: the map already looks itself up in the
list, so a second source only invites them to disagree.

**A YAML table groups types into kinds.** `internal/site/kinds.yaml`, embedded beside the
code that reads it. The kinds follow the Wikidata class each type falls under through
"subclass of" (P279), checked on Wikidata's query service:

```yaml
# Q486972 human settlement
settlement: [settlement, district in settlement, campsite]
# Q82794 region
region: [region]
# Q15324 body of water
water: [river, spring, body of water, wadi, pool, canal]
# Q271669 landform
landform:
  - mountain
  - valley
  - island
  - hill
  - mountain range
  - mountain ridge
  - cliff
  - rock
  - promontory
  - mountain pass
# Q811979 architectural structure
structure: [gate, road, altar, hall, fortification, garden, well, ford]
```

Almost every class is also a subclass of region in Wikidata, so region is matched only
by OpenBible.info's own "region". A place's kind is the first kind, in the file's order,
that lists one of its types, so a settlement on a hill is a settlement. A place with
none is `other`: today structure, tree, people group, field, forest, mine, stone heap,
room and natural area, about 50 places. "special", which OpenBible.info adds to names it
handles differently, is no kind: every such place has another type. The page's type
word stays `kind()`'s pick, so a mountain's bar still reads "Mountain".

**The map styles each kind.** Each kind but region and water has a dot in its own
colour, a `light-dark()` property beside `--water` and `--river` in `site.css`:

| Kind       | Mark                                 |
| ---------- | ------------------------------------ |
| settlement | today's dot, in `--muted`            |
| water      | its name alone, in italics, as today |
| landform   | a brown dot                          |
| structure  | a dark grey dot                      |
| other      | a smaller light grey dot             |
| region     | its name alone, spaced as today      |

A place whose location is only possible has a hollow circle in its kind's colour in
place of the dot, so the hollow circle means only "possible". A region or water has no
mark to change: one point cannot mark a sea or a land, so neither has a dot. The legend that explains
it shows whenever any possible place is in view. Each colour is checked against the
paper in light and dark.

**The build gives each place its opening view.** A region with outlines gets `bounds`
around all of them, which the map fits with padding. Any other region gets one wide
zoom, today's 5. Every other place gets one close zoom, today's 7.3. The map centres on
the place's coordinates. The constants live in Go, beside the kinds.

**The map builds the borders legend.** The list holds the outlines, so `map.ts` writes the
legend's buttons when the map opens, with `lineStyle` as today, and `Entry.astro` no
longer reads `outlines`.

**Names rank by verse count alone.** A place without a count ranks last. The landmarks,
`landmarkVerses`, the name matching and `zoom()` go.

## Risks / Trade-offs

- [The maps are nearly empty until more chapters are imported] -> Accepted: only
  imported places are shown. The modern layer still gives bearings.
- [Every map downloads every region's outlines] -> Small: a few points per outline.
- [Five dot colours compete with the site's type colours] -> Kept muted, and checked in
  light and dark.
- [About 50 places are other] -> Accepted; a kind can be added to the table later.
