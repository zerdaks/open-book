# Proposal

> Status: proposal only. Specs, design and tasks wait until the pilot chapter of
> `establish-open-book` has been imported and reviewed, so that this change builds on
> real place and event notes.

## Why

`establish-open-book` gives each place a map. Events and journeys have none, though the
vault records where they happened.

Test case: Genesis 11 and 12 take Abraham from Ur to Haran, Shechem, Bethel and Egypt.
Today the site can list those places, but not show how far apart they are or which way he
went.

## What Changes

- **A map for each event** that has a place, with a point for each of its places, in the
  style of the maps of places.
- **Journeys** drawn as a line through their stops in order. The line is straight and
  dashed, because the text seldom gives the road taken.
- **The Jordan** at every zoom level. The map service leaves it out of closer views.

A single map of the whole Bible is left out. It becomes useful once many chapters have
been imported, and can be proposed then.

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`.

### New Capabilities

- `map-layer`: maps of events and journeys, and what they show.

### Modified Capabilities

- `reading-site`: event pages link to their maps.
- `vault-model`: the order of a journey's stops, if its legs don't already give it.
- `chapter-import`: the order of stops is decided from the text and reviewed.

## Impact

- Builds on the maps of places: the same library, map service and list of landmarks.
- The sources give most places a single point, often a best guess, and list an event's
  places but not reliably in the order visited.
- Open questions for the design: where the Jordan's line comes from; how a region's
  extent is shown, if at all; and whether the shapes of land and water could be stored in
  the site, so that no service is needed.
