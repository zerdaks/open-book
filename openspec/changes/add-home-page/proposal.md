# Proposal

## Why

The site's pages are worked out and written as Markdown in one step, from `internal/vault`.
The new site needs what each page shows as plain data, from `internal/notes`. The home page
is the simplest, so it comes first.

## What Changes

- A new package, `internal/pages`, works out what each page shows. `NewHome` returns the
  home page:
  - the books that have chapters, in Bible order, each with its chapters and their links;
  - how many people, places, groups, events and periods there are.
- `internal/bible` makes `Book.Slug` public, for the links.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/pages` is new. `slug` in `internal/bible` becomes `Slug`.
- Lint: `.golangci.yml` gets a rule for `internal/pages`.
- Dependencies: none new.
