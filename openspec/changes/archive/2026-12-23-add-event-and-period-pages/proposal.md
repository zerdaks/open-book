# Proposal

## Why

Events and periods are the last two types of note without a page in `internal/pages`.

## What Changes

- `internal/notes` gets four look-ups, which work like `Members`:
  - `PartsOf`: the events that are part of an event
  - `EventsFollowing`: the events that follow an event
  - `PeriodsFollowing`: the periods that follow a period
  - `EventsIn`: the events in a period
- `internal/pages` gets `Event` with `NewEvent`, and `Period` with `NewPeriod`. Each has a
  timeline: up to three events or periods before it, and up to three after.
- A verse in a chapter that is not in the vault, such as Genesis 12:1–9, has no address. This
  also fixes the borders on the page of a place, which got one even without the chapter.

- On the page of a place, each verse of a border is its own link. Before, all the verses of a
  border were one link, which went to the first.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/notes` and `internal/pages`.
- Dependencies: none new.
