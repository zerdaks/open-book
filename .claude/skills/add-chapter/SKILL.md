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
3. Run `just check` until it finds no problem, then `just wikidata <chapter>` for each
   chapter whose decisions you changed. Fix any ID that isn't found or is for something
   else.
4. Log each decision that needed judgement in `docs/chapters.md`, with the reason or any
   doubts.
5. Show the new lines.
6. Leave everything uncommitted.

Take facts from the brief alone, not from your own knowledge. List a link in `uncertain`
only if TIPNR marks it with `?`, or another source or the text contradicts it. If one is
clearly wrong, drop it and list its field in `leave_out`.

Add an entry for every named person, place and event the sources link to, even if the
chapter doesn't name it.

Give everything its Wikidata ID, or `~` if Wikidata has none. If the chapter names or
describes something the sources lack, and no other entry covers it, add it with only that
ID. A passing mention, such as the flood in Genesis 11:10, doesn't count.

Use the site OpenBible scores highest.

Name an entry by its best-known name, such as Abraham, not Abram. If it needs a qualifier,
use the shortest that tells it apart, such as Haran (city).

Link every use of a name.
