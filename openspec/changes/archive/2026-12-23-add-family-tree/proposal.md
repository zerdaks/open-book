# Proposal

## Why

Today's page of a person shows their family tree, and `Person` in `internal/pages` does not
have it yet.

## What Changes

- `Check` in `internal/notes` refuses notes that make someone their own ancestor.
- `internal/notes` gets `FamilyTree`, which returns links to a person's line of ancestors,
  earliest first, and to their descendants, each child with their own children below.
- `Person` in `internal/pages` gets the tree, with a name and an address for each link.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/notes` and `internal/pages`.
- Dependencies: none new.
