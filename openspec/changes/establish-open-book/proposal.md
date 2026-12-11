# Proposal

## Why

Reading the Bible well means knowing who is speaking, who they are related to, where a place is, when something happened and where else a passage is echoed. Today that context is spread across study Bibles, dictionaries and websites, away from the text. Open Book puts it beside the text: an Obsidian vault of linked notes that works on its own, extended by a reading site that shows those annotations in context.

## What Changes

- A repository laid out as an Obsidian vault (`vault/`), a reading site (`site/`, Astro), the `openbook` Go command for fetching sources, importing chapters, checking the vault and generating the site (Go module at the root, `cmd/` and `internal/`), agent conventions (`agent/`) and attribution (`CREDITS.md`, `LICENSE`).
- A vault model: one note per chapter, with each verse as an addressable block and names linked in the text; one note per person, place, group, event and period; cross-references listed at the foot of each chapter note.
- Front matter based on Wikidata's property vocabulary, with each relationship stored on one side only and everything else derived.
- A chapter-by-chapter import workflow run by an agent: it fetches what one chapter needs from open sources, writes it into the vault with attribution, and reports conflicts and gaps for human review.
- A reading site that renders chapter pages with subtle, toggleable links, margin markers, a side panel, a genealogy tree and a timeline, all derived from the vault.
- A pilot chapter that exercises the whole pipeline end to end.

## Capabilities

### New Capabilities
- `vault-model`: how the vault is organised and what its notes contain — folders, note naming, verse blocks, in-text links, cross-reference sections, front-matter properties and the one-sided storage rule.
- `chapter-import`: how a chapter enters the vault — the agent workflow, sources and attribution, reuse of existing notes, re-runs that preserve curation, and the conflict-and-gap report.
- `reading-site`: what the published site does — chapter pages, link display and toggles, margin markers, the side panel, and the views derived from the vault (relationships, genealogy tree, timeline, appearances).

### Modified Capabilities
None. This is the first change in the repository.

## Impact

- New repository content only; nothing existing is affected.
- New dependencies: Astro (Node.js) to render the site, and Go for the `openbook` command. Obsidian is used to open the vault but is not a build dependency.
- External data: Theographic Bible Metadata, OpenBible.info geocoding and cross-references, STEPBible TIPNR (primary); Wikipedia and Wikidata (supplementary). All are Creative Commons with attribution, and share-alike terms from Theographic and Wikipedia apply to the published data.
- Verse text: the Berean Standard Bible, which is in the public domain, so the vault can publish whole chapters under its licence.
- Hosting: the site is publicly hosted and also runs locally. Choosing a host is outside this change.
