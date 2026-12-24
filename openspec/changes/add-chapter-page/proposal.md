# Proposal

## Why

Chapters are the last type of note without a page in the new code.

## What Changes

- `internal/pages` gets one new file, `chapter.go`, with `ChapterPage` and
  `NewChapter(all, "genesis-11")`. It has the chapter's name, its description, its verses, and the
  previous and next chapters of the Bible, each a link if it is in the vault.
- `internal/bible` gets `Chapters`, a list of every chapter in order. `ParseChapter`, `Compare` and
  `Mentions` use it and get simpler. They give the same results.
- Each verse has its number and its text in pieces: the words, the address if they are a link,
  and whether they are highlighted.

No command uses `internal/pages` yet, so the site does not change.

Not included: the margin, with its events, periods and cross-references. It comes in the next two
changes.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/pages/chapter.go`, which is new, `internal/bible` and `internal/notes/mentions.go`.
- Dependencies: none new.
