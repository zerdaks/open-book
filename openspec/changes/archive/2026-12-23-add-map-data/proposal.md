# Proposal

## Why

The site's maps load `places.json`, and the new packages cannot make it yet.

## What Changes

- `internal/model` gets `Aliases.ShortName`, "Haran" for "Haran (city)", and
  `Border.Reference`, the border's verses as text, such as "Genesis 10:19–20".
- The note schemas refuse a name with text after its brackets, such as "Haran (city) north",
  so that `ShortName` can cut a name at its brackets. `just check` refuses it from now on.
- The place schema refuses coordinates without a `place_type`, which decides what the map
  draws. `just check` refuses it from now on.
- `internal/notes` gets `BordersOf`, which returns a region's borders in Bible order, by the
  first verse each cites.
- A new package, `internal/mapdata`, returns every place that has coordinates, with what the
  maps draw of it.

No command uses the new code yet, so the site does not change. `internal/site` keeps its own code and
`kinds.yaml` until the new packages replace it.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/model`, `internal/notes` and the new `internal/mapdata`.
- Dependencies: none new.
