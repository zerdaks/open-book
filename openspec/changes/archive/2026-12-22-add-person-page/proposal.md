# Proposal

## Why

`internal/pages` works out the home page and the lists of people, places and groups, but not
the pages they link to. A person's page comes first, with only what the person's own note
says.

## What Changes

- `internal/pages` gets `NewPerson`, which returns a person's names, dates, parents,
  spouses, places of birth and death, groups, certainty and sources.
- Someone or somewhere with no note yet still shows, by name but without a link.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/pages` only.
- Dependencies: none new.
