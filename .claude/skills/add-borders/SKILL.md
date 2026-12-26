---
name: add-borders
description: Add the border descriptions of an imported Bible chapter to the vault.
disable-model-invocation: true
argument-hint: "<book>-<chapter>"
---

# Add borders

Write only to `vault/borders/` and `docs/borders.md`.

1. Read `vault/bible/*/$ARGUMENTS.md`. If missing, say to run `/add-chapter $ARGUMENTS` and
   stop.
2. Read `docs/borders.md`. Skip any border already logged.
3. Write a note for each border description left, following
   `internal/model/border.schema.yaml`. Name it `canaan-land-numbers-34-3.md`, after the
   region's note, the chapter and the first verse, and title it `Canaan (Numbers 34:3–12)`.
4. Run `just check` until it finds no problem.
5. Log each border in `docs/borders.md`, with any doubts, such as a place left out because
   it has no note.
6. Show the new lines, or say only `No borders found.`
7. If a border changes, fix its note and log it as added, with `Changed: <what and why>` as
   the reason. If it is rejected, delete its note and log it as rejected, with the reason.
8. Leave everything uncommitted.

A border description names places along a region's edge, such as Joshua 15:1-12. A town
list or a journey is not one. Take the places and their order from the passage alone, never
from your own knowledge of where they are.
