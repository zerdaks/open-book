# Proposal

## Why

Chapters share entries, so the agent's decisions need loading and checking together, as
`internal/notes` does for notes.

## What Changes

**`internal/decision`: one file.** It keeps one schema and one `Load` for the whole file. Three small
changes:

- The struct `Chapter` is renamed to `Decision`. It is the root of a decisions file.
- The rules that `go-playground/validator` checks move into the schema, and `decision` stops using
  that package.
- An event whose `verses` run backwards or span two books is refused.

**`internal/decisions`: every file.** A new package, with:

- `Decisions`: the people, places, groups, events and periods of every chapter together, by name, and
  each chapter's links and skips.
- `Load`, which reads each file in `agent/decisions` with `decision.Load`, and adds its entries. It
  refuses a file that isn't named after a chapter, a name that makes no file name, and a file name
  that's already used.
- `Check`, with one function per rule:
  1. No two entries of a type share an ID, `wikidata` included. Events and periods count as one type.
  2. No plain "Haran" beside "Haran (city)".
  3. Every name in a link has an entry.
  4. Every place in `said_to_be_the_same_as` has an entry.
  5. No entry has an ID that is skipped everywhere.
  6. Spouse and sibling choices don't contradict each other.

No command uses either package yet. `just write` keeps reading decisions as it does today.

Not included: anything that needs the sources.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/decision` changes, and `internal/decisions` is new. Nothing else uses
  `internal/decision`.
- Lint: `.golangci.yml` gets rules for `internal/decisions`, and no longer allows
  `go-playground/validator` in `internal/decision`.
- Dependencies: none new. `internal/model` still uses `go-playground/validator`.
