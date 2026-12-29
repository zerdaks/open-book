---
name: add-chapter
description: Write the decisions for a Bible chapter.
disable-model-invocation: true
argument-hint: "<book>-<chapter>"
---

# Add a chapter

Write only to `docs/decisions/` and `docs/chapters.md`.

1. Read `docs/briefs/$ARGUMENTS.yaml`. If missing, say to run `just import $ARGUMENTS` and
   stop.
2. Write `docs/decisions/$ARGUMENTS.yaml`, following
   `internal/decision/decisions.schema.yaml`.
3. Run `just check` until it finds no problem.
4. Log each decision that needed judgement in `docs/chapters.md`, with the reason or any
   doubts.
5. Show the new lines.
6. Leave everything uncommitted.

Take facts from the brief alone, not from your own knowledge. If a source is unsure of a
person's link, or another source or the verse disagrees with it, list the link in
`uncertain`. If a source is wrong, leave the fact out and list its field in `leave_out`.

Give everything its Wikidata ID, such as Q9181 for Abraham, if it has one. Look it up
online.

Use the site OpenBible scores highest. If that one has no location, such as Nod's, list
`site` in `leave_out`.

Name an entry by its best-known name, such as Abraham, not Abram. If it needs a qualifier,
use the shortest that tells it apart, such as Haran (city).

Link every use of a name, but not words like "he" or "his wife". Link Jesus by name only,
not by a title, such as "the Lord".
