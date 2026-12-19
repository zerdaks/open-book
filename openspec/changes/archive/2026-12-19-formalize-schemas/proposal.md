# Proposal

> Status: planned.

## Why

Two forms the agent writes to, or relies on, are written down twice: once in a file
the agent reads, and again in the code that enforces them. They are kept in step by
hand.

- The properties a note can have are a table in `agent/schemas/notes.md`, and again the
  `properties` map in `internal/vault/check.go`, which `just check` enforces.
- The decisions file is a commented sketch in `agent/schemas/decisions.yaml`, and again
  the shape checks in `internal/write/decisions.go`, which `just write` enforces.

Every new property, note type or decision, such as the border notes `add-map-layer`
plans, has to be added to both.

Test case: adding `border_of` today means a row in the table and an entry in the map,
and nothing fails if one of them is forgotten.

## What Changes

1. **One schema file for notes, `internal/vault/notes.yaml`, replaces
   `agent/schemas/notes.md`.** For each property it gives the note types that may store
   it, whether it is required, its value form, its Wikidata property and the inverse
   derived from it, which is never stored. The rule that every note has `aliases` and
   every annotation note `instance_of` and `sources` is stated by the required fields.
2. **`internal/write/decisions.yaml` becomes the schema for the decisions file**, in
   place of the commented sketch in `agent/schemas/decisions.yaml`: the sections, each
   entity's fields and the types that may have them (`openbible` and `site` for places
   only, `tipnr` not for events and periods), the form of each value, a verse's links
   as one pair or `~` each, and `skip` as `everywhere` or verse numbers.
3. **The commands read the schemas.** `just check` reads `notes.yaml` instead of keeping
   its own copy, and `just write` checks a decisions file's shape against
   `decisions.yaml`. Both report problems as today.
4. **What needs the sources or other files stays in code**: for notes, a link to an
   existing note or a spouse recorded on both sides; for decisions, an ID its source
   has, linked words found in the verse in order, an entity decided in one file only, a
   choice a source gives, a readable name the sources use, and a site among a place's
   candidates.
5. **What is not mechanical stays as text in the schemas**: a `description` says what a
   value means or why it was chosen, such as `verse_count` covering the whole Bible,
   `member_of` standing in for Wikidata's P172, or `choose: []` leaving a property out,
   and a comment at the top of `notes.yaml` says how properties are named.
6. **The decisions file's shape leaves the conventions.** In `agent/conventions.md`,
   "The decisions file" describes each field's form: `theographic` is a record ID
   starting with `rec`, `tipnr` TIPNR's unique name or a tribe's name, `choose` a list
   of readable names or `[]`, a verse's link `words: name` or `~`, `skip` `everywhere`
   or verse numbers. These move into `decisions.yaml`, as forms `just write` checks and
   descriptions the agent reads, and the section keeps only what is judgement: when to
   choose, what counts as a period, which entities to name, and when to skip. Two forms
   are checked for the first time: the `rec` prefix and the form of a `tipnr`.
7. **References follow.** `agent/conventions.md` and the comments in `internal/write`,
   `internal/brief` and `internal/vault` point to the schemas.

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`. The change skips specs: what a note or a decisions
file may hold does not change, only where it is written down.

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- Each schema sits next to the code that enforces it and is built into `openbook`, so
  no command looks for it at run time. The agent reads it there; the conventions link
  to it, and the `/add-chapter` skill reaches it through them.
- `internal/vault/check.go`: the `properties` map and its value forms come from
  `notes.yaml`.
- `internal/write/decisions.go`: the shape checks give way to `decisions.yaml`; the
  checks against the sources and other files stay.
- `agent/schemas/notes.md` and `agent/schemas/decisions.yaml` are deleted;
  `agent/schemas/` keeps only `report.md`, which no code reads.
- `agent/conventions.md`: "The decisions file" shrinks to a pointer to the schema and
  its judgements.
- Lands before `add-map-layer`, so its border notes and border decisions are written
  in the new form only.
- Nothing in `vault/` or `agent/decisions/` changes, and `just check` and `just write`
  report the same as before, besides the two new forms, which today's decisions meet.
