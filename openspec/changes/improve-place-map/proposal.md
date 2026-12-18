# Proposal

> Status: built and merged (pull requests 17 and 18). The richer map it began, with maps
> of events and journeys, continues in `add-map-layer`.

## Why

`establish-open-book` gives each place a map that shows land, water and the Bible's
places, and nothing else. Nothing on it ties the Bible's world to the one a reader
knows: no scale, no country, no city of today. Every place looks equally certain and
equally important, though some locations are only possible, and some places are named
hundreds of times and others once.

Test case: Ur's map shows Ur and its neighbours, but not that it lies near Basra in
today's Iraq, how far it is from Babylon, or that Babylon is named in 257 verses and
Erech in a handful.

## What Changes

1. **Anchoring the place map**: a larger map, a scale, a button that shows today's
   borders, countries and large cities, off until the reader asks, and a button that
   returns the map to the place.
2. **Clearer places**: a place whose location is only possible drawn as a ring, with a
   legend while one is in view, and the most named places, by their verse count, shown
   first and larger where names compete for room.
3. **The confidence row** on a place's page reads like the date notes: "703 out of 1000
   _from OpenBible.info_".

Left out, and proposed in `add-map-layer`: the Jordan at every zoom, maps of events and
journeys, and relief.

Left out altogether:

- **Deserts and fertile land as a tint.** The map service has no land cover below zoom
  7, and what it has closer in is a scatter of fields, not regions.
- **A full-screen map.**

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`. The change skips specs.

### Modified Capabilities

- `reading-site`: a place's map shows today's borders, countries and cities when the
  reader asks, a scale, a way back to the place, and possible locations as rings. Its
  requirement now rules out the first ("land, water and places in the Bible only").

## Impact

- Builds on the maps of places: the same library, map service, list of landmarks and
  dialog. No new source and no new service.
- Place pages carry each place's verse count, and `places.json` its certainty and verse
  count.
- Landmarks have no verse count until their chapter is imported, so they rank as if
  named in 50 verses.
