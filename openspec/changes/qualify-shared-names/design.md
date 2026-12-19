# Design

## Context

See proposal.md for why. Today:

- `internal/brief` gathers, for a chapter, the TIPNR and Theographic records of the
  entities its verses name, and renders them into the brief. It sees only the chapter's
  records.
- `internal/write` matches each decided entity to its existing note by a source ID,
  then by name (`matchNotes`). When the note's path differs from the decided name,
  `Chapter` renames it: it writes the new note, removes the old, rewrites every note
  linking to the old name in a property (`entitiesToWrite`), and lists the chapters
  still linking to it (`listStaleChapters`).
- `agent/conventions.md`, "Names and qualifiers": "When a second one arrives, rename
  the first in the file that decides it, and in every file whose `verses` use it."

TIPNR's unique name has the form `AltName|UnifiedName@FirstRef-LastRef`, such as
`Aphek@Jos.12.18-1Sa`. Every person, place and other named entity of the Bible has
one, and two entities never share one.

## Goals / Non-Goals

**Goals:**

- A shared name is known and qualified on the entity's first import.
- No code path renames a note.
- The vault and its decisions follow the new rule before the rename code goes.

**Non-Goals:**

- Choosing qualifiers mechanically: it stays a judgement, by the existing order of
  preference (relation, role, type, place).
- Events and periods, whose names are Theographic's titles and are not shared.
- Exceptions for well-known names: every shared name is qualified, Noah's too.

## Decisions

**TIPNR decides what is shared.** Two entities share a name if their TIPNR unique names
have the same unified name: the part before `@`, after any `|`. Kinds do not matter: a
place and a person called Canaan share it, since a note's name is unique across the
vault. Alternative: Theographic's names, rejected because Theographic files one person
under several records, such as Babylon and Babel, and would report clashes that are
not there.

**The lookup is built once.** `internal/sources` gains an index from unified name to
TIPNR entities, built from the `Library` it already loads. The brief and `just write`
both use it, so they never disagree.

**The brief shows it beside the record.** Each TIPNR record in the brief gains a field,
"shares its name with", listing the other entities' unique names and descriptions, such
as `Aphek@1Ki.20.26-2Ki (city of Aram)`. It sits where the agent already reads the
record, so no new section is needed.

**`just write` refuses a bare shared name.** For a person, place or group with a `tipnr`
decision, if its readable name has no qualifier and the index gives its unified name to
another entity, `write` stops with a decision error naming the others. This makes the
convention impossible to miss.

**Renames become a refusal.** `Chapter` drops the `renamed` map, the rename branch of
`entitiesToWrite` and `listStaleChapters`, and `Result.Removed` for renames. If a
decided entity's matched note has another path, `write` stops: "X's note is `y`, but
the decisions name it `z`". Alternative: keep renames for rare corrections, rejected:
with clashes known up front, a correction is a one-off the user makes with Obsidian's
own rename, which updates every link.

**Migrate before removing.** The 14 names are qualified through the existing rename
code first, by editing `agent/decisions/genesis-11.yaml` and running
`just write genesis-11`, which rewrites the notes and every link to them. The rename
code is removed after.

## Risks / Trade-offs

- [TIPNR splits one entity into two unique names] → `write` would refuse a name that
  is not shared. The agent reports it as a conflict, and the inconsistencies file
  (`cmd/openbook/inconsistencies.yaml`) records the merge, as it does for other source
  errors.
- [An entity has no TIPNR record] → It cannot be checked, as today. Groups and places
  without one are rare; the brief says when a record is missing.
- [A note must move after all, such as when an identification is corrected] → `write`
  stops and says so; the user renames it in Obsidian, which rewrites the links.

## Migration Plan

1. Land the index, the brief's field and the bare-name refusal.
2. Run `just write genesis-11`: it refuses 14 names, six of them with notes. Give each
   a qualifier in `agent/decisions/genesis-11.yaml`, run it again, and let the existing
   rename code move the six notes and their links.
3. Remove the rename code. `just write genesis-11` then writes nothing new.

Rollback: revert the commits; the qualified notes are valid either way.
