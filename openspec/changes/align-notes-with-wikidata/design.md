# Design

## Context

See proposal.md for why. The note schemas in `internal/vault` record each gap from
Wikidata as `x-gap`, on a property or on a value type in `common.schema.yaml`, and
`TestTypeSchemas_AlignWithWikidata` fails a datatype or scope gap that has none. The
writer (`internal/write`) produces every note from the sources and the decisions files,
so a note changes by changing the schema and the writer, then running `just write` for
each imported chapter. `internal/site`, `internal/graph` and `internal/brief` read the
notes' properties by name.

## Goals / Non-Goals

**Goals:**

- No `x-gap` left in any schema, and the alignment test allows none.
- Every note follows the schemas, written by `just write`, never by hand.

**Non-Goals:**

- Exporting to Wikidata, or editing it.
- Changing the site's look beyond what a changed property needs.

## Decisions

**Each fix is decided before it is built.** A fix's open question (proposal.md, Open
Questions) is its first task: it is settled with the user and recorded in this file,
under the fix's heading below, before any code. The default is Wikidata's own form:
the property, item or value that Wikidata uses for the same statement, looked up on
Wikidata, not guessed.

**A fix lands whole.** It changes the schema, removes its `x-gap`, teaches the writer,
rewrites the notes with `just write`, and updates the readers and the agent's
conventions, so `just check` and `just test` pass after each fix.

**Order.** Nesting comes first, since fixes 1, 2 and 11 change the same three
properties and the writer must learn nesting before the qualifiers can move. Shinar is
decided with it. The fixes that change one property each follow. Links as items comes
last among the note fixes, since it touches every linking property. `decisions.yaml`
and `borders.yaml` are independent and come at the end.

1. Nesting, with Shinar (fixes 2 and 11)
2. Items for words (fix 1)
3. Several values (fix 9)
4. Inverses stored (fix 8)
5. `participant` off periods (fix 7)
6. `ethnic_group` (fix 4)
7. `verses` (fix 3)
8. Dates as Wikidata times (fix 6)
9. No value (fix 10)
10. Links as items (fix 5)
11. `decisions.yaml` and `borders.yaml` as JSON Schema (fix 12)

## Decided

Each fix's decision is recorded here as its first task settles it.

**Nesting (fix 2): won't fix.** Obsidian does not support nested properties: its
Properties panel shows them as raw text, Bases cannot use them, and a link inside one
is not a property link. So `certainty`, `chronology` and `sources` stay at the top of
the note, and their scope `x-gap`s stay as accepted gaps.

**Shinar (1.5).** Its doubt, whether Shinar is a place of its own, is stated as
`said_to_be_the_same_as` (P460) Babylon in place of `certainty`, as Wikidata states
such a doubt. A decisions file gives it as `said_to_be_the_same_as` on a place; the writer writes it on
both notes, since P460 holds both ways, and adds TIPNR, which gives it, to their
sources; `just check` checks both sides, as for `spouse`.

## Risks / Trade-offs

- [Every note is rewritten many times] -> each fix rewrites through `just write` and is
  reviewed by its diff of `vault/`, which git keeps.
- [Obsidian's Properties panel cannot edit nested values] -> accepted, since Wikidata's
  model nests; the notes stay plain YAML.
- [A source or a value has no Wikidata item] -> its fix decides how to state it, and
  the decision is recorded here.
