# Proposal

## Why

`internal/pages` works out what the home page shows. The lists of people, places and groups
are the next simplest pages: everything they need is already in `internal/notes`.

## What Changes

- `internal/pages` gets `NewPeople`, `NewPlaces` and `NewGroups`. Each returns a list of
  entries, with a name and a link to its page.
- People and places also have how many verses name them, and are listed most named first.
  Groups are listed by name.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/pages` only.
- Dependencies: none new.
