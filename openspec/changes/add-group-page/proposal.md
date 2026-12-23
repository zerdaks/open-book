# Proposal

## Why

`internal/pages` works out a person's page, but not a group's, which the list of groups and
a person's "Member of" link to.

## What Changes

- `internal/notes` gets `Members`, which returns links to the people in a group, eldest
  first, and `Subgroups`, which returns links to the groups that are part of it.
- `internal/pages` gets `NewGroup`, which returns a group's names, members, the group it is
  part of, its subgroups, certainty, mentions and sources.

Not included: a group's events. They come later, for people and groups together.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/notes` and `internal/pages`.
- Dependencies: none new.
