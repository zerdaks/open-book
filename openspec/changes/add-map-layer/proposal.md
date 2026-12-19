# Proposal

> Status: proposal only. Specs, design and tasks wait until each part below is decided.
> `improve-place-map` has already anchored the place map and made its places clearer.

## Why

Only places have maps. Events have none, though the vault records where they happened,
and regions such as Canaan show only as a single point.

Test case: Genesis 11 and 12 take Abraham from Ur to Haran, Shechem, Bethel and Egypt.
Today the site lists those places, but cannot show how far apart they are.

## What Changes

1. **Event maps.** Each event that has a place gets the same map as a place, with the
   event's places marked. The vault already holds the data. Open question: how closely
   it matches a place's map, in its header and in where its link leads without scripts.
2. **Regions as the text describes them.** Some passages trace a border by naming
   places: Genesis 10:19 runs Canaan's from Sidon toward Gerar and Gaza, then toward
   Sodom and Gomorrah, as far as Lasha; Joshua 15 traces Judah's. Each such description
   becomes one outline: its places, in the order the verse names them, joined by
   straight lines. Each outline cites its verses, and a region described more than once
   has one outline per description. A region the text never describes keeps its name as
   a label. Open question: how the vault records a description and its places.

All new geographic data comes from OpenStreetMap or Wikidata, and is credited with its
licence. Nothing is drawn by hand or traced from a picture. A feature neither of them
has is left out.

Neither Wikidata nor OpenStreetMap gives ancient borders: Wikidata gives a region a
single point, and OpenStreetMap maps today's world. An outline uses only the
coordinates its places already have.

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`.

### New Capabilities

- `map-layer`: maps of events, outlines of regions, and where their geographic data
  comes from.

### Modified Capabilities

- `reading-site`: event pages link to their maps, and region pages show their outlines.
- `vault-model`: a region's border descriptions, each with its verses and its places in
  order.
- `chapter-import`: a chapter that describes a border adds that description. Chapters
  arrive in any order, so each description stands alone and none depends on another.

## Impact

- Builds on the place map: the same library, map service, list of places and dialog.
- In Genesis 11, 4 of 20 events have a place, and only "Abraham enters Canaan" has
  several. Its places beyond Canaan and Haran arrive with Genesis 12.
- No imported chapter describes a border yet. The first would be Genesis 10 (Canaan);
  Joshua 15 (Judah) is the fullest.
- OpenStreetMap data keeps its licence, the Open Database License, which asks for
  credit and that the data stays under the same licence. Wikidata's is CC0.
  `CREDITS.md` lists each source.
