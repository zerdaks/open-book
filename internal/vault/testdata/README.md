# Test fixtures

`vault/` is a small, hand-written vault that follows `agent/conventions.md`. Tests for
the vault checker and the site generator run against it.

It is not imported and not published. Its names are real so that tests read naturally,
but its facts, dates and source IDs are illustrative, not taken from the sources, and
source IDs start with `test-`.

Verse text is the Berean Standard Bible, which is in the public domain, taken from
<https://bereanbible.com/bsb.txt> on 2026-12-11 (SHA-256 `2ac3af1de52d4e68261cba91d85c320b7eadc6560e830d99e591767b8ff5ca96`).
It stands in for the vault's translation, which is not yet chosen.

It covers:

- a chapter with name links, a link to a qualified note, unresolved links and
  cross-references to unimported chapters
- three generations (Terah, Abraham, Isaac) and two siblings (Abraham, Haran)
- spouses recorded on both sides (Abraham, Sarah)
- a person and a place that share a name (`haran-son-of-terah`, `haran-city`)
- a group with `part_of`, and a person who is `member_of` it
- a journey with two ordered legs, the first dated and the second not
- a period that `follows` another
