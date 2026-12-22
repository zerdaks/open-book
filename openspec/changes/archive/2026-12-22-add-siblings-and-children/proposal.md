# Proposal

## Why

The person page in `internal/pages` has only what the person's own note says, in the note's
order. Today's page also shows children, which no note stores, and lists siblings eldest
first.

## What Changes

- `internal/notes` gets `Siblings` and `Children`, which return links to a person's siblings
  and children, eldest first.
- `Person` in `internal/pages` gets both.

No command uses either package yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/notes` and `internal/pages`.
- Dependencies: none new.
