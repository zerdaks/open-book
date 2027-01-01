# Proposal

> Status: borders are built, though no chapter has one yet. Event maps are not.

## Why

Only places have maps. Events have none, though the vault records where they happened.
Without a border, a region such as Canaan shows only as a name at a single point.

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
   straight lines. Each outline cites its verses and has its own line style. A region
   described more than once has one outline per description, drawn over one another,
   and the reader can show or hide each. A region the text never describes keeps its
   name as a label.
3. **Borders are added on their own, chapter by chapter**, after the chapter is
   imported, with their own skill, log and notes:

   | | Skill | Decisions | Notes written by | Notes | Log |
   | --- | --- | --- | --- | --- | --- |
   | Chapters | `/add-chapter` | `docs/decisions/` | `just write` | `vault/places/` and others | `docs/chapters.md` |
   | Borders | `/add-borders` | none | the skill | `vault/borders/` | `docs/borders.md` |

   Each description is its own note, linked to its region's note, which does not change.

No new geographic data is stored: an outline uses only the coordinates its places
already have. Neither Wikidata nor OpenStreetMap gives ancient borders, and nothing is
drawn by hand or traced from a picture.

## Capabilities

Provisional. These build on `establish-open-book`. The change skips specs.

### New Capabilities

- `map-layer`: maps of events and outlines of regions, and the data they are drawn
  from.
- `border-import`: adding a chapter's border descriptions, after the chapter is
  imported.

### Modified Capabilities

- `vault-model`: border notes, each with its region, verses and places in order.
- `reading-site`: event pages link to their maps, and region pages list their borders.

## Impact

- Builds on the place map: the same library, map service, list of places and dialog.
- In Genesis 11 and 12, 5 of 22 events have a place, and only "Abraham enters Canaan" has
  several: seven.
- No imported chapter describes a border yet. The first would be Genesis 10 (Canaan);
  Joshua 15 (Judah) is the fullest.
- `/add-chapter`, `just import` and `just write` are unchanged.
- Border notes' properties are in `internal/model/border.schema.yaml`, and the rule
  `rules/border_places.rego` checks that their places have notes.
