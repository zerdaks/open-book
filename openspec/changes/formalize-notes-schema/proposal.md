# Proposal

> Status: proposal only. Design and tasks follow once it is accepted.

## Why

The properties a note can have are written down twice: as a table in
`agent/schemas/notes.md`, which the agent reads, and as the `properties` map in
`internal/vault/check.go`, which `just check` enforces. The two are kept in step by hand,
and every new property or note type, such as the border notes `add-map-layer` plans,
has to be added to both.

Test case: adding `border_of` today means a row in the table and an entry in the map,
and nothing fails if one of them is forgotten.

## What Changes

1. **One schema file, `agent/schemas/notes.yaml`, replaces `agent/schemas/notes.md`.**
   For each property it gives the note types that may store it, whether it is
   required, its value form, its Wikidata property and the inverse derived from it,
   which is never stored. The rule that every note has `aliases` and every annotation
   note `instance_of` and `sources` is stated by the required fields.
2. **`just check` reads the schema** instead of keeping its own copy. The check of a
   value's form, of where a property may be stored, and of derived properties being
   left out work as today, from the file. The rules that span notes, such as a link
   to an existing note or a spouse recorded on both sides, stay in code.
3. **What is not mechanical stays as text in the file**: a `description` on a property
   says what its value means or why it was chosen, such as `verse_count` covering the
   whole Bible or `member_of` standing in for Wikidata's P172, and a comment at the
   top says how properties are named.
4. **References follow.** `agent/conventions.md` and the comments in `internal/write`,
   `internal/brief` and `internal/vault` point to the new file.

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`. The change skips specs: what a note may hold does
not change, only where it is written down.

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- `internal/vault/check.go`: the `properties` map and its value forms come from the
  file. `openbook check` reads it from `agent/schemas/`, as `openbook write` reads
  `agent/decisions/`: Go cannot embed a file outside its package's folder.
- `agent/schemas/notes.md` is deleted.
- Lands before `add-map-layer`'s border notes, so they are added to the new file only.
- Nothing in `vault/` changes, and `just check` reports the same as before.
