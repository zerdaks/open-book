---
name: add-borders
description: Add the border descriptions of an imported Bible chapter to the vault.
disable-model-invocation: true
argument-hint: "<book>-<chapter>"
---

# Add borders

Add the border descriptions of the chapter $ARGUMENTS by following the rules below.

1. **Read** the chapter note, `vault/bible/<book>/<chapter>.md`. If it does not exist,
   the chapter is not imported: stop, and tell the user to run `/add-chapter` first.
2. **Decide** the chapter's borders file, in the form of `internal/borders/borders.yaml`.
   If the chapter describes no border, write no file: stop, and tell the user so.
3. **Write** the notes with `just borders <chapter>`. If it lists problems, correct the
   borders file and run it again. If it cannot run, stop and show the user why.
4. **Check** the vault with `just check`, and correct what it reports.

Leave everything uncommitted, and show the user each description written, with its
verses and places.

## Rules

- A border description is a passage that traces where a region ends by naming places
  along its edge, such as Genesis 10:19 for Canaan or Joshua 15:1–12 for Judah. A list of
  a region's towns, a journey, or the land "from Dan to Beersheba" is not one.
- Each description is one entry under its region: its verses, and the places it names on
  the border, in the order the text names them. The outline joins them in that order and
  closes back to the first.
- Leave out a place the passage names that is not on the border, such as a town said to
  lie within it.
- Name the region and its places by their readable names, as the decisions files give
  them. A place no decisions file gives is not yet imported: tell the user, and leave the
  description out until it is.
- A description that names fewer than three places draws no outline: leave it out.
- A chapter that describes one region twice has two entries under it.
- Never choose a style or edit a border note: `just borders` keeps each style and gives
  a new description the next free one.
