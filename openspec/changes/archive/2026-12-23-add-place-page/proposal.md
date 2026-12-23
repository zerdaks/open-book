# Proposal

## Why

Places have no page in `internal/pages` yet. People and groups do.

## What Changes

- `internal/notes` gets four look-ups. Each goes through the notes and keeps those that point at
  the place, as `Members` does:
  - `PlacesIn`: what is inside it, by file name
  - `BornIn`: who was born there, eldest first
  - `DiedIn`: who died there, eldest first
  - `EventsAt`: what happened there, earliest first
- `internal/pages` gets `Place` and `NewPlace`.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/notes` and `internal/pages`.
- Dependencies: none new.
