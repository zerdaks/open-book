# Design

## Context

The repository is new: it holds only `openspec/`. See proposal.md for motivation and the specs for required behaviour. The design was agreed step by step in conversation before this change was written; this document records how those decisions are carried out.

Three parts share one repository: an Obsidian vault edited by people and an agent; Go tools, which the agent runs and which generate the site's pages from the vault; and a static Astro site that renders those pages. Each must work without the others' tooling getting in its way.

## Goals / Non-Goals

**Goals:**
- The vault works fully in Obsidian on its own, using links, backlinks, properties and aliases.
- The site extends the vault with what Obsidian cannot show, without the vault having to mirror it.
- The import of one chapter is repeatable, attributable and reviewable as one change.

**Non-Goals:**
- Choosing a public host or setting up deployment.
- A map view, phone layouts, personal notes or reader contributions.
- Naming every agent tool in advance; tools are added as the pilot chapter shows they are needed.

## Decisions

### Repository layout

```
open-book/
├── go.mod            Go module for agent tools and the site generator
├── cmd/              one folder per tool
├── internal/         shared Go code (reading notes, front matter, links)
├── vault/            the Obsidian vault
├── site/             the Astro site: layouts, CSS and small scripts
├── agent/            conventions.md and import reports
├── hooks/            git hooks (pre-push)
├── .claude/          Claude Code settings and session hook
├── openspec/
├── justfile
├── .golangci.yml
├── README.md
├── CREDITS.md
└── LICENSE
```

- **Vault in a subfolder, not the repository root.** Opening the root in Obsidian would index tooling, specs and `node_modules`. Obsidian's excluded-files setting only hides them from some views. Alternative considered: root as vault with exclusions.
- **Go module at the root.** The user's choice. Go builds only `.go` files, so it ignores `vault/`; Astro reads only the pages the generator writes. The standard `cmd/` and `internal/` layout keeps tools small and shared code private.
- **Licences split by folder.** `vault/` carries the share-alike licence its sources require (Theographic, Wikipedia); code is under MIT. `LICENSE` holds only the MIT text, so GitHub detects it; `CREDITS.md` links the vault's licence, which CC permits in place of a copy.

### Tooling

- **Follows the owner's other Go repositories.** The justfile recipes, the `hooks/pre-push` hook (secret scan, then `just lint test`), the golangci-lint configuration and the session-start hook that shows `openspec list` match code-tree, algo-go and the others, so the repository works like its siblings. The Astro side uses TypeScript, ESLint, Prettier with the Astro plugin, Vitest and `astro check`.
- **A working skeleton from the start.** golangci-lint fails with no Go code and Vitest fails with no tests, so setup adds one small real function and test on each side. `just lint test`, and so the pre-push hook, pass from the first commit.
- **Not copied:** bats, until there are shell scripts to test; and editor or launch settings such as `.claude/launch.json` and `.vscode/`.

### Notes and properties

- **File and folder names are slugs, with no spaces.** This applies across the repository, the vault included: `vault/bible/song-of-songs/song-of-songs-2.md`, `vault/people/zechariah-prophet.md`, `agent/reports/genesis-12.md`. Spaces need quoting in the shell and escaping in URLs, and book names bring their own spaces and leading numbers. The readable name is the first entry in `aliases`, which Obsidian's link suggestions use and the site shows; links in text therefore carry display text, such as `[[abraham|Abram]]` and `[[hebrews-11#^v8|Hebrews 11:8]]`. The cost is that Obsidian's file list, tabs and graph show slugs. Alternative considered: readable names with spaces as file names, which read better in Obsidian.
- **Property names are Wikidata English labels in snake_case** (`instance_of`, `time_period`, `start_time`). Spaces are valid in Obsidian property names but awkward in the generator's code and in YAML queries. Alternative considered: labels with spaces, or Wikidata IDs such as `P22`, which no one can read.
- **The conventions document maps each property to its Wikidata ID.** Some Wikidata labels are long or split across several properties (Wikidata separates "located in the administrative territorial entity" from "located in or next to body of water"). We use one short name, such as `located_in`, and record which Wikidata property it corresponds to.
- **Provenance per note, not per fact.** Front matter is flat, so Wikidata-style qualifiers on individual facts cannot be expressed. Each note carries `sources`, `certainty` where relevant, and the entity's ID in each source that has one (`theographic_id`, `tipnr_id`, `wikidata`), which imports use to find the note again.
- **Verse text is the Berean Standard Bible.** The user's choice. It is modern and fairly literal, close in style to the ESV the user reads, and in the public domain, so the vault can publish whole chapters under CC BY-SA. The ESV and the RSVCE, which the user also reads, are under copyright and allow only limited quotation. The text comes from the translators' own `bsb.txt` at bereanbible.com, recording its download date and checksum because the file is not versioned. Alternatives considered: the World English Bible and the KJV, also public domain but further from the ESV; eBible.org's USFM files, which carry poetry and headings the notes do not use.
- **One translation per vault.** Only chapter notes hold verse text, and their name links are woven into it, so the text and its links belong to one translation. Everything else (annotation notes, relationships, cross-references, an event's `verses`) addresses verses by `<book>-<chapter>#^v<number>`, never by words, and note names carry no translation. A second translation would therefore need only its own linked chapter text, most simply shown by the site generator as an alternative text beside the vault's own, plus a verse-number mapping for translations that number verses differently, such as Catholic editions of the Psalms. Not built now; recorded so the limit is a known choice.
- **Verse blocks use `^v<number>`.** Block IDs are native to Obsidian and hidden in reading view. Alternative considered: one heading per verse, which gives tidier links but turns a chapter into a stack of headings.

### Derivation

- **Inverse relationships are computed when the site is generated.** The generator loads every note, using the same parsing in `internal/` as the vault checker, builds an in-memory graph with typed edges from front matter and "mentions" edges from links in verse text, and derives children, siblings, members, appearances and orderings from it. At the vault's size (thousands of notes) this takes well under a second. Alternative considered: storing both directions, as Meta's TAO does for speed and Wikidata does by hand; both need sync machinery that this project does not.
- **Obsidian shows what it natively can.** Backlinks show the inverse unlabelled. No embedded queries are added to notes, since the labelled views belong to the site.

### Site

- **Go generates the pages as plain Markdown; Astro renders them unchanged.** `cmd/sitegen` reads `vault/` and writes one standard Markdown page per chapter and per annotation into `site/src/pages/`, which is generated and ignored by git. It writes no HTML, CSS or JavaScript. Astro renders the pages with its built-in Markdown pages and two layouts, chapter and entry, and no custom loader, Markdown plugin or integration. All logic about the vault lives in Go, where it is tested with `go test`. Alternative considered: an Astro content loader and Markdown plugin in TypeScript, which would put the vault logic in a second language beside the checker's.
- **Addresses mirror the vault's folders.** A chapter is at `/bible/<book>/<book>-<chapter>/` and an annotation at `/<folder>/<name>/`, such as `/people/abraham/`. The folder in a link's address gives its annotation type, so CSS can style and hide each type with attribute selectors and links need no extra markup.
- **What the generator writes.** Wikilinks become Markdown links to those addresses, with the display text kept. Verses become numbered paragraphs without their block IDs. Derived relationships, appearances and sources become headings and lists. Margin markers are links to the event, period or cross-referenced verse placed inside the verse's paragraph, and CSS moves them into the margin. The timeline is an ordered list, already sorted by date and then by `follows`. The genealogy tree is nested lists of ancestors and descendants.
- **TypeScript is limited to small browser scripts.** Written by hand and served by Astro, they switch the toggles' CSS classes, open the side panel, make the tree's nested lists expandable, open and close the full-screen view with `<dialog>`, and give each verse paragraph its `v<number>` ID so that links to a verse land on it. Together they are expected to stay under 100 lines.
- **The panel shows the entry page itself.** Opening an entry loads its page and shows its content beside the passage, so the panel and the page can never differ, and no server is needed.
- **The build runs the generator first.** `just run` and `just build` run `sitegen` before Astro, so the pages always match the vault.

### Import workflow

- **The agent works from `agent/conventions.md`.** It is the written form of the vault-model and chapter-import specs, plus practical rules such as how to find an existing note and how to write the report. It is the first thing to write, because both the agent and the pilot depend on it.
- **Review is a git change.** An import leaves its changes uncommitted, or on a branch. The user reviews the diff, edits notes directly to correct them, and commits to accept. Only committed content is part of the vault. Alternative considered: a status property per note, rejected by the user.
- **The report is kept with the chapter.** The conflict-and-gap report is written to `agent/reports/<book>-<chapter>.md` and committed with the chapter, so the decisions taken remain on record.
- **Re-runs respect accepted corrections through the report.** A correction made during review is recorded in that chapter's report, and a re-run reads the report and keeps those values. This keeps corrections out of the notes themselves. Alternative considered: a list of locked properties in each note's front matter, which is simpler for the agent but adds bookkeeping to notes.
- **Tools follow need.** The first likely tool is a vault checker in `cmd/` that verifies the conventions: required properties present, one-sided storage respected, spouses in agreement, note names unique and verse blocks well formed. Others, such as fetching a chapter's data from a source, are added if the pilot shows the agent struggles without them.

## Risks / Trade-offs

- [Theographic's periods and groups data is incomplete] → Expect gaps in the report, and more manual curation for those types.
- [Name collisions are discovered late] → When a second Zechariah arrives, the existing note must be renamed with a qualifier. Obsidian updates links on rename, and the agent must do the same for links it writes outside Obsidian; the vault checker catches any it misses.
- [Agent adds facts from its own knowledge] → The conventions forbid it, every fact carries a source, and review sees each change.
- [Share-alike licence spreads to the published data] → Accepted; stated in `CREDITS.md` and on the credits page.
- [Cross-references from OpenBible.info have no kind] → They are shown as unlabelled links ranked by relevance; kinds can be added later by hand.
- [Wikidata coverage of minor figures is thin] → It is supplementary only, so missing items do not block an import.

## Migration Plan

Not applicable: there is no existing content or deployment.

## Open Questions

- **Pilot chapter.** Genesis 11 is suggested, for its dense genealogy and the start of a journey.
