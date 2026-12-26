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
2. Write a note for each border, following `internal/model/border.schema.yaml`. Name it
   `canaan-land-numbers-34-3.md`, after the region's note, the chapter and the first verse,
   and title it `Canaan (Numbers 34:3–12)`.
3. Run `just check` until it finds no problem.
4. Log each border in `docs/borders.md` as added with any doubts, or as skipped with the
   reason.
5. Show the new lines, or say only `No borders found.`
6. If a border changes, fix its note and log it as added with `Changed: <what and why>`. If
   it is rejected, delete its note and log it as rejected with the reason.
7. Leave everything uncommitted.

A border description names places along a region's edge, such as Joshua 15:1-12. A town
list or a journey is not one. The text need not close the border: the map does. Take the
places and their order from the passage alone, not from your own knowledge.

Skip a border if you are unsure the passage gives enough to draw it.
