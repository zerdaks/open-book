# Proposal

## Why

Today's pages of people and groups list their events and periods, and `Person` and `Group` in
`internal/pages` do not have them yet.

## What Changes

- `internal/notes` gets `EventsOf` and `PeriodsOf`, which return links to the events and to the
  periods that a person or group took part in, earliest first.
- `Person` and `Group` in `internal/pages` get `Events` and `Periods`, with a name and an
  address for each.
- The sort loses the rule for a note with no verse, which only a mixed list needed.
- Today's pages have events and periods in one list. The new ones have two.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/notes` and `internal/pages`.
- Dependencies: none new.
