# Proposal

> Status: proposal only. Specs, design and tasks wait until each part below is decided.
> `improve-place-map` has already anchored the place map and made its places clearer.

## Why

Only places have maps. Events and journeys have none, though the vault records where
they happened. The Jordan, the line half the Bible's journeys cross, is missing at the
zoom every map opens at, and nothing shows the hills and valleys that shaped the routes.

Test case: Genesis 11 and 12 take Abraham from Ur to Haran, Shechem, Bethel and Egypt.
Today the site lists those places, but cannot show how far apart they are or which way
he went.

## What Changes

Each part can be released on its own, once decided.

- **A map for each event** that has a place: the same map as a place's, with the
  event's places marked. Open question: how closely it matches a place's map, in its
  header and in where its link leads without scripts.
- **Journeys**: a straight, dashed line through a journey's stops in order, since the
  text seldom gives the road taken. Open question: how the vault records the order,
  for example with Wikidata's start point, destination point and an ordered `location`.
- **The Jordan at every zoom.** The map service draws it only from zoom 8, closer than
  any map opens at. Open question: how its line is fetched and stored. It waits for a
  chapter that names the Jordan.
- **Relief**: shading that shows hills and mountains, such as the Taurus, the Zagros and
  the Jordan valley. Open question: whether it is worth a second source, since
  elevation isn't in OpenStreetMap.
- **Regions and kingdoms as areas**, such as the Kingdom of Judah. Open question: where
  their extent comes from. No reliable open source gives it before Persian times:
  Wikidata and Pleiades give a single point, OpenHistoricalMap has nothing, and the maps
  on Wikipedia are drawings. The Ancient World Mapping Center publishes areas for the
  Persian, Hellenistic and Roman periods, which could serve the New Testament. Until a
  source is found, a region keeps its name as a label.

All new geographic data comes from OpenStreetMap, Wikidata or another reliable, citable
source, and is credited with its licence. Nothing is drawn by hand or traced from a
picture. A feature without such a source is left out.

Left out:

- **Ancient roads**, until journeys need them. The Ancient World Mapping Center has the
  Roman roads.
- **A map of a person's life, or of a chapter's places**, until event maps show what
  they need.
- **A single map of the whole Bible**, until many chapters have been imported.

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`.

### New Capabilities

- `map-layer`: maps of events and journeys, and where their geographic data comes from.

### Modified Capabilities

- `reading-site`: event pages link to their maps.
- `vault-model`: the order of a journey's stops.
- `chapter-import`: the order of stops is decided from the text and reviewed.

## Impact

- Builds on the place map: the same library, map service, list of places and dialog.
- In Genesis 11, 4 of 20 events have a place, and only "Abraham enters Canaan" has
  several. Its places beyond Canaan and Haran arrive with Genesis 12.
- The sources list an event's places, but not in the order visited.
- Data stored with the site keeps its source's licence: OpenStreetMap's is the Open
  Database License, which asks for credit and that the data stays under the same
  licence. `CREDITS.md` lists each source.
