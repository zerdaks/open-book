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

Take facts from the brief alone, not from your own knowledge. List a doubtful link in
`uncertain`, and leave out a wrong one.

Give everything its Wikidata ID, if it has one. If the sources lack something in the
chapter, add it with only that ID.

Use the site OpenBible scores highest.

Name an entry by its best-known name, such as Abraham, not Abram. If it needs a qualifier,
use the shortest that tells it apart, such as Haran (city).

Link every use of a name.
