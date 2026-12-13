# Design

## Context

The repository is new: it holds only `openspec/`. See proposal.md for motivation and the specs for required behaviour. The design was agreed step by step in conversation before this change was written; this document records how those decisions are carried out.

Three parts share one repository: an Obsidian vault edited by people and an agent; the `openbook` Go command, which fetches sources, gathers what they say about each chapter, writes the notes from the agent's decisions, checks the vault and generates the site's pages; and a static Astro site that renders those pages. Each must work without the others' tooling getting in its way.

## Goals / Non-Goals

**Goals:**

- The vault works fully in Obsidian on its own, using links, backlinks, properties and aliases.
- The site extends the vault with what Obsidian cannot show, without the vault having to mirror it.
- The import of one chapter is repeatable, attributable and reviewable as one change.

**Non-Goals:**

- Choosing a public host or setting up deployment.
- Maps of events and journeys (see `add-map-layer`), phone layouts, personal notes or reader contributions.

## Decisions

### Repository layout

```
open-book/
├── go.mod            Go module for the openbook command
├── cmd/openbook/     the openbook command: fetch, import, write, check, site
├── internal/         shared Go code (reading notes, front matter, links)
├── vault/            the Obsidian vault
├── site/             the Astro site: layouts, CSS and small scripts
├── agent/            conventions.md, file schemas, import decisions and reports
├── hooks/            git hooks (pre-push)
├── .claude/          Claude Code settings, session hook and add-chapter skill
├── openspec/
├── justfile
├── .golangci.yml
├── README.md
├── CREDITS.md
└── LICENSE
```

- **Vault in a subfolder, not the repository root.** Opening the root in Obsidian would index tooling, specs and `node_modules`. Obsidian's excluded-files setting only hides them from some views. Alternative considered: root as vault with exclusions.
- **Go module at the root.** The user's choice. Go builds only `.go` files, so it ignores `vault/`; Astro reads only the pages the generator writes. The standard `cmd/` and `internal/` layout keeps the command small and shared code private.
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
- **Cross-references keep their scores, and none is dropped.** OpenBible.info seeds each cross-reference's votes from its own data and lets visitors vote it up or down, and the published score can be negative. The chapter note writes the score after the link, as in `[[hebrews-11#^v8|Hebrews 11:8]] (24)`, and the site shows it, so readers judge for themselves. The votes are visitors', not scholars', so they inform and do not decide. Alternative considered: leaving out references with a negative score, or below some other cutoff, which would be arbitrary and hide links that may be useful.
- **Dates are labelled as traditional chronology.** Every date comes from Theographic, which follows a traditional chronology (creation in 4004 BC, as Ussher had it) that is widely disputed, above all for the early chapters of Genesis. A note with a date therefore records `chronology: traditional`, `openbook check` enforces it, and the site shows it beside the dates. A property, rather than only a sentence on the site, keeps the label in Obsidian and in copies of the vault, and leaves room for dates from another chronology. Alternatives considered: `certainty`, which is about the whole note, not its dates; leaving the dates out.
- **Verse text is the Berean Standard Bible.** The user's choice. It is modern and fairly literal, close in style to the ESV the user reads, and in the public domain, so the vault can publish whole chapters under CC BY-SA. The ESV and the RSVCE, which the user also reads, are under copyright and allow only limited quotation. The text comes from the translators' own `bsb.txt` at bereanbible.com, recording its download date and checksum because the file is not versioned. Alternatives considered: the World English Bible and the KJV, also public domain but further from the ESV; eBible.org's USFM files, which carry poetry and headings the notes do not use.
- **One translation per vault.** Only chapter notes hold verse text, and their name links are woven into it, so the text and its links belong to one translation. Everything else (annotation notes, relationships, cross-references, an event's `verses`) addresses verses by `<book>-<chapter>#^v<number>`, never by words, and note names carry no translation. A second translation would therefore need only its own linked chapter text, most simply shown by the site generator as an alternative text beside the vault's own, plus a verse-number mapping for translations that number verses differently, such as Catholic editions of the Psalms. Not built now; recorded so the limit is a known choice.
- **Notes are read with goldmark.** `internal/vault` reads front matter with a YAML library and the body with goldmark, the standard Go Markdown parser, plus its `wikilink` and `hashtag` extensions. It recognises every link and tag form Obsidian can write, so `openbook check` can report forms the conventions do not use rather than miss them, and links inside code stay text. The verse and cross-reference formats are the vault's own and are read by its own code. Alternatives considered: hand-written patterns, enough for the forms the conventions use but blind to the rest; `goldmark-obsidian`, which covers more syntax but is early, aimed at rendering, and brings in dependencies the vault does not need.
- **Verse blocks use `^v<number>`.** Block IDs are native to Obsidian and hidden in reading view. Alternative considered: one heading per verse, which gives tidier links but turns a chapter into a stack of headings.

### Derivation

- **Inverse relationships are computed when the site is generated.** The generator loads every note, using the same parsing in `internal/` as `openbook check`, builds an in-memory graph with typed edges from front matter and "mentions" edges from links in verse text, and derives children, siblings, members, appearances and orderings from it. At the vault's size (thousands of notes) this takes well under a second. Alternative considered: storing both directions, as Meta's TAO does for speed and Wikidata does by hand; both need sync machinery that this project does not.
- **Obsidian shows what it natively can.** Backlinks show the inverse unlabelled. No embedded queries are added to notes, since the labelled views belong to the site.

### Site

- **Go generates the pages as plain Markdown; Astro renders them unchanged.** `openbook site` reads `vault/` and writes one standard Markdown page per chapter and per annotation into `site/src/pages/`, which is generated and ignored by git. It writes no HTML, CSS or JavaScript. Astro renders the pages with its built-in Markdown pages and two layouts, chapter and entry, and no custom loader, Markdown plugin or integration. All logic about the vault lives in Go, where it is tested with `go test`. Alternative considered: an Astro content loader and Markdown plugin in TypeScript, which would put the vault logic in a second language beside the checker's.
- **Addresses mirror the vault's folders.** A chapter is at `/bible/<book>/<chapter>/`, such as `/bible/ruth/1/`: its note's name repeats the book because wikilinks find notes by name alone, but an address has the book in its folder. An annotation is at `/<folder>/<name>/`, such as `/people/abraham/`. The folder in a link's address gives its annotation type, so CSS can style and hide each type with attribute selectors and links need no extra markup.
- **What the generator writes.** Wikilinks become Markdown links to those addresses, with the display text kept. Verses become numbered paragraphs without their block IDs. Derived relationships, appearances and sources become headings and lists. A verse's margin note is a list before its paragraph, linking its periods, events and highest-scored cross-references; when there are more, its last item counts them and holds the full list with scores. CSS moves the list into the margin, and a script makes the count a button. A separate box per marker was tried and dropped: with real chapters, where a verse can have 26 cross-references, the boxes ran far below their verses. The timeline is an ordered list, already sorted by date and then by `follows`. The genealogy tree is nested lists of ancestors and descendants.
- **TypeScript is limited to small browser scripts.** Written by hand and served by Astro, they switch the toggles' CSS classes, open a margin note's full list, open the side panel, make the tree's nested lists expandable, open and close the full-screen view with `<dialog>`, and give each verse paragraph its `v<number>` ID so that links to a verse land on it. Together they are expected to stay under 200 lines, apart from the map's.
- **Maps are drawn by MapLibre from OpenFreeMap's shapes of land and water.** A place's page carries its coordinates in its front matter, and its link to OpenStreetMap opens the map instead when scripts run. The library is part of the site, and both it and the shapes load only when a reader opens a map. Every map shows the places that have a page and a short list of landmarks, whose coordinates come from OpenBible.info. Alternatives considered: embedding Google Maps, rejected because it has no dark mode without an account and shows the modern world; drawing the maps ourselves, rejected as too much work.
- **The panel shows the entry page itself.** Opening an entry loads its page and shows its content beside the passage, so the panel and the page can never differ, and no server is needed.
- **The build runs the generator first.** `just run` and `just build` run `openbook site` before Astro, so the pages always match the vault.

### Import workflow

- **The agent works from `agent/conventions.md`.** It is the written form of the vault-model and chapter-import specs, plus practical rules such as how to find an existing note and how to write the report. It is the first thing to write, because both the agent and the pilot depend on it.
- **Review is a git change.** An import leaves its changes uncommitted, or on a branch. The user reviews the diff, corrects a decision in the chapter's decisions file and runs `write` again, and commits to accept. Only committed content is part of the vault. Alternative considered: a status property per note, rejected by the user.
- **The decisions and the report are kept with the chapter.** The decisions file, `agent/decisions/<book>-<chapter>.yaml`, and the conflict-and-gap report, `agent/reports/<book>-<chapter>.md`, are committed with the chapter, so every decision and its reason remain on record.
- **Re-runs respect accepted corrections through the decisions file.** A correction made during review is a changed decision, and a re-run of `write` replays the committed decisions, so it keeps every correction. Anything new in the brief that no decision covers, such as a name added by a source update, `write` leaves out and lists for the agent. This keeps corrections out of the notes themselves. Alternative considered: a list of locked properties in each note's front matter, which adds bookkeeping to notes.
- **Go does everything deterministic; the agent decides only what needs judgement.** Work that gives the same output for the same input is written once in Go and tested, rather than redone by the agent on each import, where it could slip or add facts of its own: fetching, gathering a chapter's facts, checking and generating the site. The agent's part is the decisions, because that is where the judgement is: matching a source's name to the BSB's words, an ambiguous name, a note's name and qualifier, sources that disagree, and the report. Alternative considered: tools added only when the pilot shows the agent struggling, which leaves every import's mechanical work to the agent.
- **One command, five subcommands, each doing one thing.** `cmd/openbook` builds one program, sharing the code in `internal/`:
  - `openbook fetch` downloads every source into `tmp/` and records each file's download date and SHA-256 checksum.
  - `openbook import <chapter>` gathers what the sources say about one chapter into a brief at `tmp/briefs/<book>-<chapter>.md`, and writes nothing in the vault. It is a pure key lookup: the chapter's verse references find the verses, the names and the cross-references, and the IDs found with them find the entities' records. The agent decides from the brief.
  - `openbook write <chapter>` writes the chapter's notes into the vault from the sources and the agent's decisions. It gathers the sources' facts with the same lookup as `import`, which gives the same facts as the brief, rather than parsing the brief, which is written for the agent to read. It writes the chapter note, and the annotation notes of the entities the decisions name, found by source ID or created. Every value comes from the sources through a fixed formatting rule, such as a name to its slug or a reference to a verse link. An entity's note is written from its whole record, so it comes out the same whichever chapter writes it. A second run changes nothing.
  - `openbook check` checks the vault against the conventions and changes nothing: required properties present, no unknown properties, one-sided storage respected, spouses and siblings in agreement, note names unique and verse blocks well formed. It is run on its own, after an import or after notes are edited by hand; no other subcommand runs it.
  - `openbook site` writes the site's pages (see Site).
- **Sources come only from their publishers.** `fetch` downloads each source from its publisher's own address, never through a third party that repackages it, so what the vault cites is what the publisher released. Each publishes only whole files, so `fetch` downloads them whole, once, and `import` reads a chapter's part from the copies. Alternative considered: the Free Use Bible API at bible.helloao.org, which serves the BSB, the cross-references and Theographic one chapter at a time but is a third party, and does not serve TIPNR or the geocoding data.
- **`import` gathers; it does not decide.** The brief lists, verse by verse, the verse text, every name the sources record in it with its identification in each source, the cross-references, and each entity's facts and candidate locations, with nothing chosen. An entity's facts are the fields that fill a property in the property table, with its names, IDs and short descriptions; nothing else would reach the vault. The agent decides from it, so every decision is in one place and `import` has no edge cases. Alternative considered: `import` writing the notes itself and linking each name whose target is certain, leaving the rest to the agent; rejected because it splits each note between code and agent, and the line between them becomes a set of edge cases (spellings that differ from TIPNR's, a group listed under a place, several candidate locations) that is hard to follow. The cost is that the agent decides routine names too, where it could slip; review of the decisions catches that.
- **The agent decides; `write` writes.** The agent records its decisions in a small file, one per chapter: which word in a verse links to which entity, each new note's name, and which source to follow where they disagree. It writes no vault content, so nothing in the vault can drift from the sources, and its only prose is the report, which is not part of the vault. A note's body is left for the user's own prose, which `write` keeps. Alternative considered: the agent writing the notes and `check` comparing them with the sources; rejected because the checker needs the same formatting rules plus the comparison, and still lets drift in until it is caught.
- **An entity is decided once, for the whole vault.** A decisions file names entities by readable name with their source IDs, lists each verse's links in order, and lists the source IDs to skip, in some verses or everywhere. `write` reads every chapter's file, so an entity decided for one chapter is known in all, its note comes out the same whichever chapter writes it, and a correction is made in one place. Alternative considered: each file standing alone, which repeats decisions and lets them drift apart.
- **`write` converts Theographic's years.** Theographic counts a year 0, as astronomers do (its creation in `-4003` is Ussher's 4004 BC), and the conventions do not, so `write` moves its years BC back by one.
- **TIPNR identifies most names.** For each person and place it lists every verse that names them, marking repeats within a verse (`Gen.12.4a`, `Gen.12.4b`), so the brief can say who each name in a verse is without judgement. Its name forms follow the ESV; where the BSB spells a name differently, the agent finds the BSB's word. Its file is a documented, tab-separated text: one block per entity, a header line with relations, then one line per name form with its verses.

## Risks / Trade-offs

- [Theographic's periods and groups data is incomplete] → Expect gaps in the report, and more manual curation for those types.
- [Name collisions are discovered late] → When a second Zechariah arrives, the existing note must be renamed with a qualifier. Obsidian updates links on rename; outside Obsidian the agent changes the name decision and runs `write` again for each chapter that links the note; `openbook check` catches any they miss.
- [Agent adds facts from its own knowledge] → The conventions forbid it, every fact carries a source, and review sees each change.
- [Share-alike licence spreads to the published data] → Accepted; stated in `CREDITS.md` and on the credits page.
- [Cross-references from OpenBible.info have no kind] → They are shown as unlabelled links with their scores, highest first; kinds can be added later by hand.
- [Wikidata coverage of minor figures is thin] → It is supplementary only, so missing items do not block an import.

## Migration Plan

Not applicable: there is no existing content or deployment.

## Open Questions

- **Pilot chapter.** Genesis 11 is suggested, for its dense genealogy and the start of a journey.
