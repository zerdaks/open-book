# Proposal

> Status: proposal only. Specs, design and tasks wait until the pilot chapter of
> `establish-open-book` has been imported and reviewed, so that this change builds on
> how imports actually behave.

## Why

The vault records the narrative of the canonical text: who, where, when and which
passages echo each other. Much of what makes a passage worth studying lies outside
that: the texts it quotes or that grew from it, the ideas it is read through, and what
each tradition claims it means. The owner's own research (for example, on Enoch from
Genesis 5 to Metatron, the katechon, and the gods of the nations) is almost entirely of
this kind, and the vault has no place for any of it.

Test case: Genesis 5:24 says God "took" Enoch; Jude 14–15 quotes 1 Enoch; 3 Enoch and
later Jewish tradition identify Enoch with the angel Metatron. Today the vault can hold
Enoch and the two verses, but not 1 Enoch, not Metatron, and not the claim that links
them.

## What Changes

- **Works outside the canon.** A note type for texts such as 1 Enoch, 3 Enoch, the
  Talmud, the Zohar and the Corpus Hermeticum, with cross-references from canonical
  verses into passages of those works (Jude 1:14 to 1 Enoch 1:9).
- **Concepts.** A note type for ideas and beings the text or its readers name but that
  are not people, places, groups, events or periods: the Watchers, the Nephilim, the
  katechon, the divine council, Metatron.
- **Attributed claims.** A way to record what a tradition or author claims, and on what
  passage, without the vault or the agent deciding: "Enoch is Metatron, according to
  3 Enoch", "the katechon is the Roman Empire, according to Tertullian and Chrysostom".
  The agent still adds nothing of its own; it records who claims what.
- **New sources**, openly licensed, for these texts and traditions, such as Sefaria for
  Jewish texts, public-domain translations of 1 Enoch, and CCEL for the Church Fathers.
- **Topic imports** beside chapter imports: concepts and claims are not found by reading
  one chapter's data, so the agent needs a way to import a topic, such as Metatron.
- **The reading site** shows works, concepts and claims beside the passages they concern,
  under the same toggles as other annotations.

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`.

### New Capabilities

- `extra-canonical-works`: notes for texts outside the canon, their passages, and
  cross-references into them.
- `concepts`: notes for ideas and beings that are not narrative entities.
- `attributed-claims`: what a tradition or author claims, about what, on which passage,
  recorded without judgement.

### Modified Capabilities

- `vault-model`: new note types and folders; provenance per claim alongside the current
  provenance per note.
- `chapter-import`: new sources, and topic imports beside chapter imports.
- `reading-site`: works, concepts and claims shown beside the text and in entries.

## Impact

- Revisits one decision of `establish-open-book`: "provenance per note, not per fact".
  Attributed claims need per-claim provenance; the likely answer is a note per claim,
  which leaves existing notes unchanged.
- Expands the source list beyond the six sources and the Berean Standard Bible, each
  with its licence checked against the vault's CC BY-SA.
- The owner's research in the separate `notes` repository stays personal and
  unpublished; it can link to the vault's verse and entity addresses.
- Open questions for the design: how claims are modelled and named; how a topic import
  is scoped and reviewed; how much of each work's text the vault holds; and how the site
  presents competing claims fairly.
