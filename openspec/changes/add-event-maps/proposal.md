# Proposal

> Status: proposal only. The design and tasks are written when it is built, so that they
> match the code.

## Why

Only places have maps. The vault records where events happened, but an event's page only
lists its places, so the reader cannot see where they are or how far apart.

Test case: "Abraham enters Canaan" goes from Haran into Canaan. Its page names both, but
not that Haran is far to the north.

## What Changes

- **An event's map.** An event with at least one place that has coordinates gets the same
  map as a place, opened from its page.
- **All its places in view.** The map marks each of the event's places that has
  coordinates, and opens with all of them in view. An event with one such place opens as
  that place's own map does.
- **Its other places** stay in the page's list and are not on the map as the event's.
- **Without scripts**, the link opens OpenStreetMap around the same places.

Left out:

- **Routes.** The map draws no line between an event's places, since the vault does not
  record the way taken.
- **Maps of periods and people.** They can be proposed once event maps are in use.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Builds on the place map. No new source, library or map service, and the notes do not
  change.
- Of the 20 events in Genesis 11, 4 have a place with coordinates, and only "Abraham
  enters Canaan" has more than one: 2 of its 7, Canaan and Haran. The other 5 have no note
  yet.
- Takes over the event maps of `add-map-layer`, which was archived before they were built.
