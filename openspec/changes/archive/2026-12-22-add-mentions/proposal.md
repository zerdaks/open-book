# Proposal

## Why

A person's page lists the verses that mention them, and `internal/pages` does not have that
yet.

## What Changes

- `internal/notes` gets `Mentions`, which returns a link to each verse that names someone,
  in Bible order. A verse that names them twice is listed once.
- `Person` in `internal/pages` gets the list.
- The home page and the mentions share one function for a chapter's address.

Not included: the text of each verse, which today's page shows beside the link. It comes
with the chapter page.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/notes` and `internal/pages`.
- Dependencies: none new.
