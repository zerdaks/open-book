# Proposal

## Why

Most of the pages still to come list events and periods in order, and `internal/notes` cannot
put them in order yet.

## What Changes

- The event schema requires `verses`. `just check` refuses an event without one from now on.
- `internal/notes` gets `EventsInOrder` and `PeriodsInOrder`, which return a link to every
  event and every period, earliest first.

No command uses the two methods yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/model` and `internal/notes`, and made-up events in the tests of
  `internal/model`, `internal/vault` and `internal/write`, which need a verse.
- Notes: none. All 20 events in `vault/` have verses.
- Dependencies: none new.
