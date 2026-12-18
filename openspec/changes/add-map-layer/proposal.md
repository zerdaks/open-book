# Proposal

> Status: proposal only. Specs, design and tasks are not written yet. The first stage,
> anchoring the place map, is built (pull request 17).

## Why

`establish-open-book` gives each place a map that shows land, water and the Bible's
places, and nothing else. Nothing on it ties the Bible's world to the one a reader
knows: no scale, no country, no city of today. The Jordan is missing at the zoom the map
opens at. Events and journeys have no map at all, though the vault records where they
happened and in what order.

Test case: Genesis 11 and 12 take Abraham from Ur to Haran, Shechem, Bethel and Egypt.
Today the site lists those places, but cannot show how far apart they are, which way he
went, or where they lie today.

## What Changes

A richer map, built in stages that can each be released on its own. Stages 3 to 6 are
not yet decided: what they show, and how, is settled before they get a design.

1. **Anchoring the place map** (built): a larger map, a scale, a button that shows
   today's borders, countries and large cities, off until the reader asks, and a button
   that returns the map to the place.
2. **Clearer places** (decided): a place whose location is only possible drawn apart
   from one whose location is known, and the most named places, by their verse count,
   given more weight than the rest.
3. **The Jordan at every zoom** (undecided). The map service draws it only from zoom 8,
   closer than any map opens at.
4. **A map for each event** that has a place (undecided): the same map as a place's,
   with the event's places marked, and zoomed to fit them all.
5. **Journeys** (undecided): a line through a journey's stops in order. The line is
   straight and dashed, because the text seldom gives the road taken.
6. **Relief** (undecided): shading that shows hills and mountains, such as the Taurus,
   the Zagros and the Jordan valley.

All new geographic data comes from OpenStreetMap, Wikidata or another reliable, citable
source, and is credited with its licence. Nothing is drawn by hand or traced from a
picture. A feature without such a source is left out.

Left out:

- **Regions and kingdoms as areas**, such as the Kingdom of Judah. No reliable open
  source gives their extent before Persian times: Wikidata and Pleiades give a single
  point, OpenHistoricalMap has nothing, and the maps on Wikipedia are drawings. The
  Ancient World Mapping Center publishes areas for the Persian, Hellenistic and Roman
  periods, which could serve the New Testament later. Regions keep their names as labels.
- **Deserts and fertile land as a tint.** The map service has no land cover below zoom
  7, and what it has closer in is a scatter of fields, not regions.
- **Ancient roads**, until journeys need them. The Ancient World Mapping Center has the
  Roman roads.
- **A map of a person's life, or of a chapter's places**, until event maps show what
  they need.
- **A single map of the whole Bible**, until many chapters have been imported.
- **A full-screen map.**

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`.

### New Capabilities

- `map-layer`: maps of events and journeys, what every map shows, and where its
  geographic data comes from.

### Modified Capabilities

- `reading-site`: a place's map shows today's borders, countries and cities when the
  reader asks, a scale, and a way back to the place, which its requirement now rules out
  ("land, water and places in the Bible only"); event pages link to their maps.
- `vault-model`: the order of a journey's stops, if its parts and their `follows` don't
  already give it.
- `chapter-import`: the order of stops is decided from the text and reviewed.

## Impact

- Builds on the maps of places: the same library, map service, list of landmarks and
  dialog.
- New data stored with the site, such as the Jordan's line, keeps its source's licence:
  OpenStreetMap's is the Open Database License, which asks for credit and that the data
  stays under the same licence. `CREDITS.md` lists each source.
- The sources give most places a single point, often a best guess, and list an event's
  places but not reliably in the order visited.
- Without scripts, a place's map link opens OpenStreetMap at its point. An event with
  several places has no single point, so its link needs another fallback.
- Open questions for stages 3 to 6: where the Jordan's line comes from and how it is
  stored; how an event's map differs from a place's; how a journey's stops are ordered in
  the vault; and whether relief is worth a second source.
