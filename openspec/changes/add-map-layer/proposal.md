# Proposal

> Status: planned. `improve-place-map` has already anchored the place map and made its
> places clearer.

## Why

Only places have maps. Events have none, though the vault records where they happened,
and regions such as Canaan show only as a single point.

Test case: Genesis 11 and 12 take Abraham from Ur to Haran, Shechem, Bethel and Egypt.
Today the site lists those places, but cannot show how far apart they are.

## What Changes

1. **Event maps.** Each event that has a place with coordinates gets the same map as a
   place, with the event's places marked and all of them in view. The vault already
   holds the data.
2. **Regions as the text describes them.** Some passages trace a border by naming
   places: Genesis 10:19 runs Canaan's from Sidon toward Gerar and Gaza, then toward
   Sodom and Gomorrah, as far as Lasha; Joshua 15 traces Judah's. Each such description
   becomes one outline: the places Claude reads as its corners, in order, joined by
   straight lines. Each outline cites its verses and keeps one style for good. A region
   described more than once has one outline per description, drawn over one another,
   and the reader can show or hide each. A region the text never describes keeps its
   name as a label.
3. **Borders are added on their own, chapter by chapter**, after the chapter is
   imported, with their own skill, decisions, command and notes:

   | | Skill | Decisions | Command | Notes |
   | --- | --- | --- | --- | --- |
   | Chapters | `/add-chapter` | `agent/decisions/` | `just write` | `vault/places/` and others |
   | Borders | `/add-borders` | `agent/borders/` | `just borders` | `vault/borders/` |

   Each description is its own note, linked to its region's note, which does not change.

No new geographic data is stored: an outline uses only the coordinates its places
already have. Neither Wikidata nor OpenStreetMap gives ancient borders, and nothing is
drawn by hand or traced from a picture.

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`. The change skips specs.

### New Capabilities

- `map-layer`: maps of events and outlines of regions, and the data they are drawn
  from.
- `border-import`: adding a chapter's border descriptions, after the chapter is
  imported.

### Modified Capabilities

- `vault-model`: border notes, each with its region, verses, places in order and style.
- `reading-site`: event pages link to their maps, and region pages list their borders.

## Impact

- Builds on the place map: the same library, map service, list of places and dialog.
- In Genesis 11, 4 of 20 events have a place, and only "Abraham enters Canaan" has
  several. Its places beyond Canaan and Haran arrive with Genesis 12.
- No imported chapter describes a border yet. The first would be Genesis 10 (Canaan);
  Joshua 15 (Judah) is the fullest.
- `/add-chapter`, `just import` and `just write` are unchanged.
- Builds on `formalize-schemas`: border notes' properties are in
  `internal/model/border.schema.yaml`, and `internal/borders/borders.schema.yaml` follows the
  form of `internal/write/decisions.schema.yaml`, so that change lands first.
