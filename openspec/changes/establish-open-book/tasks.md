# Tasks

## 1. Repository setup

- [x] 1.1 Create `vault/` with the folders `bible/`, `people/`, `places/`, `groups/`, `events/` and `periods/` and a minimal `.obsidian/` configuration; verify that opening `vault/` in Obsidian shows only these folders
- [x] 1.2 Initialise the Go module `github.com/zerdaks/open-book` at the root, on Go 1.26.4 and with `ignore ./site/node_modules`; add a skeleton `internal/vault` package with one real function (formatting a verse block ID, `^v<number>`) and its test; verify `go build ./...` and `go test ./...` succeed
- [x] 1.3 Scaffold the Astro site in `site/` with TypeScript, ESLint, Prettier with the Astro plugin, Vitest and `astro check`, a placeholder page and one tested helper; verify the site builds, serves locally, and `npm test`, `npm run lint` and `npm run check` pass in `site/`
- [x] 1.4 Add `.gitignore` covering `.DS_Store`, `tmp`, Go build output, `site/node_modules`, `site/dist`, `site/.astro` and Obsidian's per-user workspace files; verify `git status` shows none of them after a build
- [x] 1.5 Copy `.golangci.yml` from code-tree, rewriting its import rules for this repo (standard library by default, a YAML library in `internal/vault`, `internal/` from `cmd/`, testify in tests, `os/exec` denied); verify golangci-lint passes on the skeleton
- [x] 1.6 Write the `justfile` following code-tree: `default`, `install`, `githooks` and `update` in the setup group, and `test`, `lint`, `run` and `build` in the dev group, with npm commands run in `site/`, Go tests through tparse, golangci-lint v2.15.0 and shellcheck over the hooks; verify every recipe runs
- [x] 1.7 Add `hooks/pre-push` identical to the other repos (betterleaks scan, then `just lint test`); verify `just githooks` sets `core.hooksPath` to `hooks` and shellcheck passes on the hook
- [x] 1.8 Copy the Claude hooks from code-tree: `.claude/settings.json` and `.claude/hooks/openspec-summary.sh` (executable); verify the hook prints `openspec list` as a system message when run directly
- [x] 1.9 Write `README.md` in the shape of the other repos: a short description, a Running section (`brew install just`, `just install`, `just run`) and a layout table; verify the documented commands run as written
- [x] 1.10 Write `LICENSE` (MIT, for code) and a `CREDITS.md` that links the share-alike licence for `vault/` and lists the six sources with author, licence and link; verify every source named in the proposal appears
- [x] 1.11 Verify `just lint test` passes on the skeleton and the pre-push hook succeeds

## 2. Conventions

- [x] 2.1 Write `agent/conventions.md` covering folders, file and note naming as slugs, qualifiers, readable names and aliases, verse blocks, in-text links and the cross-reference section; verify each vault-model requirement is covered
- [x] 2.2 Add the property table: every property, the note types that store it, its Wikidata ID and one-sided storage rule, checked against wikidata.org; verify each ID resolves to the intended property
- [ ] 2.3 Add the import rules: allowed sources, reusing existing notes, unresolved links, the report format at `agent/reports/<book>-<chapter>.md`, recording accepted corrections and re-runs; verify each chapter-import requirement is covered
- [ ] 2.4 Write example notes for one chapter, person, place, group, event (with legs) and period as test fixtures outside `vault/`; verify they follow the conventions by reading them against the property table

## 3. Vault checker

- [ ] 3.1 Implement front matter, link and verse-block parsing in `internal/`; verify with unit tests over the example fixtures
- [ ] 3.2 Implement `cmd/vaultcheck` to report missing required properties, unknown properties, stored inverses, spouses who disagree, duplicate note names and malformed verse blocks; verify with unit tests where each rule has a passing and a failing fixture
- [ ] 3.3 Document how to run the checker in `agent/conventions.md`; verify the documented command runs as written against the fixtures

## 4. Reading site

- [ ] 4.1 Implement the content loader that reads `../vault` and the Markdown plugin that converts wikilinks and verse links, tagging each link with its annotation type; verify with tests over the example fixtures
- [ ] 4.2 Build the in-memory graph and derive children, siblings, group members, appearances, events per person and place, and event and period order; verify with unit tests for each derived relationship
- [ ] 4.3 Render one page per chapter with previous and next links and verse numbers; verify the fixture chapter renders with block IDs hidden and links working
- [ ] 4.4 Add subtle link styling and a toggle per annotation type; verify switching off places leaves people and groups marked
- [ ] 4.5 Add margin markers for events, periods and cross-references beside their verses, covered by the toggles; verify an event spanning verses 1–5 shows its marker there
- [ ] 4.6 Render entry pages for every annotation, with labelled stored and derived relationships, appearances and sources; verify the fixture person page lists derived children and siblings
- [ ] 4.7 Add the side panel that opens an entry beside the passage and replaces its content on the next click; verify the text stays visible with the panel open
- [ ] 4.8 Add the genealogy tree, expandable up and down, in person entries; verify it shows the fixture family across three generations
- [ ] 4.9 Add the timeline in event and period entries, ordered by date and then by `follows`; verify an undated event appears after the dated event it follows
- [ ] 4.10 Add the expand control for the tree and timeline; verify closing it returns to the passage with the panel open
- [ ] 4.11 Add the credits page generated from `CREDITS.md`; verify every source appears
- [ ] 4.12 Verify the site builds with no network access, by building with networking disabled

## 5. Pilot chapter

Blocked until the translation is chosen.

- [ ] 5.1 Import the pilot chapter (Genesis 11 suggested) by following `agent/conventions.md`; verify the chapter note and its annotation notes are created and the report lists conflicts and gaps with their sources
- [ ] 5.2 Run the vault checker on the result; verify it reports no errors
- [ ] 5.3 Review the import as one change, settle the reported conflicts, record corrections and commit; verify the commit contains the chapter, its notes and its report
- [ ] 5.4 Re-run the pilot import; verify the accepted corrections remain and no duplicate notes are created
- [ ] 5.5 Update `agent/conventions.md` and add tools in `cmd/` for anything the pilot showed was missing; verify a re-run follows the updated conventions

## 6. Integration

- [ ] 6.1 Open `vault/` in Obsidian after the pilot; verify verse links, name links, aliases and backlinks work, and cross-references to unimported chapters show as unresolved
- [ ] 6.2 Build and serve the site from the pilot vault; verify the chapter page, toggles, margin markers, side panel, tree, timeline and credits work with real data

## Workflow follow-up

- Choose the translation, which unblocks group 5.
- Archive the change after the pilot has been reviewed and accepted.
