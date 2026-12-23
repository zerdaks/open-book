# Proposal

## Why

Dates in `internal/model` are plain numbers, such as -1996, and `internal/pages` passes them
on as they are. Each page that shows a date would have to turn it into "1996 BC" itself.

## What Changes

- `internal/model` gets `Year`, a year that words itself: "1996 BC", "AD 30", or nothing for
  no date. Every date on a person, event or period is one.
- `Born` and `Died` on `Person` in `internal/pages` become text, such as "1996 BC".

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/model`, `internal/notes`, which compares years, and `internal/pages`.
- Dependencies: none new.
