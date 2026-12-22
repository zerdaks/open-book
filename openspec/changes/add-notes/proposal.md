# Proposal

## Why

`internal/model` loads one note, but nothing loads the whole vault into its structs, goes
from one note to another, or checks that the notes agree with each other.

## What Changes

- A new package, `internal/notes`, handles all the notes:
  - `Load` reads every file in `vault/` into its struct and stops at the first bad note.
  - `Person`, `Place` and the other note types follow a link to its note.
  - `Check` stops at the first notes that do not agree, such as a spouse listed on one
    side only.
- `internal/model` gets structs for a chapter's text: `ChapterText`, `Verse`, `Link` and
  `CrossReference`, and `ChapterText.Validate`, which checks their rules.
- The rules are those of `just check`, and one new one: only a chapter has text. The text
  in `abraham.md` and `shelah-son-of-arphaxad.md` is removed.

No command uses `internal/notes` yet. `just check` and the others keep using
`internal/vault`.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/notes` is new, and `internal/model` gets the text structs.
- Vault: `people/abraham.md` and `people/shelah-son-of-arphaxad.md` lose their text.
- Docs: `agent/conventions.md` no longer allows text in a note that is not a chapter.
- Lint: `.golangci.yml` gets rules for `internal/notes`.
- Dependencies: none new. `internal/notes` reads a chapter's text line by line, without a
  Markdown parser.
