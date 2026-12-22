---
name: add-borders
description: Add the border descriptions of an imported Bible chapter to the vault.
disable-model-invocation: true
argument-hint: "<book>-<chapter>"
---

# Add borders

Write only to `agent/borders/` and `agent/reports/`.

1. Read the note of the chapter $ARGUMENTS. If missing, say to run `/add-chapter` and stop.
2. Read the chapter's borders file and report, if any. Keep their decisions.
3. Find each border description.
4. Write them to `agent/borders/<chapter>.yaml`, shaped like `internal/borders/borders.schema.yaml`.
   If there are none, write no file.
5. Run `just borders <chapter>`. Fix what it lists. If it cannot run, show why and stop.
6. Run `just check`. Fix what it lists.
7. Write `agent/reports/<chapter>-borders.md`, shaped like
   `agent/schemas/borders-report.md`, even with no borders.
8. Show each description and conflict.
9. Leave everything uncommitted.

A border description names places along a region's edge, such as Joshua 15:1-12. A town
list or a journey is not one.

- List places in the order the border runs.
- Use the names the decisions files use.
- Leave out a description with fewer than three places, or one with a place not yet
  imported.
- Give a region described twice two entries.
- Don't choose a style or edit a border note.
