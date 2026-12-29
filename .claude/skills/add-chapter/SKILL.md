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
4. Log each decision in `docs/chapters.md` with the reason or any doubts.
5. Show the new lines.
6. Leave everything uncommitted.

Take facts from the brief alone, not from your own knowledge. Only Wikidata IDs, such as
Q9181 for Abraham, are looked up online. If the sources disagree, are unsure, or contradict
the text, leave the fact out.

Name an entry by its best-known name, such as Abraham, not Abram. If it needs a qualifier,
use the shortest that tells it apart, such as Haran (city).

Link every use of a name, but not words like "he" or "his wife". Link Jesus by name only,
not by a title, such as "the Lord".
