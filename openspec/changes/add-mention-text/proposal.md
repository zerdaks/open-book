# Proposal

## Why

Today's pages show each verse beside its link under "Mentioned in", with the name in bold. The
pages in `internal/pages` only have the link.

## What Changes

- `internal/model` gets `Verse.Parts`, which splits a verse into plain text and links, without
  the `==` marks of its highlights. It replaces `Verse.Replace`, which only its own test uses.
- `internal/notes`: `Mentions` returns each verse along with its link.
- `internal/pages`: each mention on `Person`, `Place` and `Group` gets the text of the verse in
  pieces, with the name marked. Astro will make it bold.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/model`, `internal/notes` and `internal/pages`.
- Dependencies: none new.
