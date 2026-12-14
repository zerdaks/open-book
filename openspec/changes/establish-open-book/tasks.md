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
- [x] 2.3 Add the import rules: allowed sources, reusing existing notes, unresolved links, the report format at `agent/reports/<book>-<chapter>.md`, recording accepted corrections and re-runs; verify each chapter-import requirement is covered
- [x] 2.4 Write example notes for one chapter, person, place, group, event (with legs) and period as test fixtures outside `vault/`; verify they follow the conventions by reading them against the property table
- [x] 2.5 Add the `add-chapter` skill in `.claude/skills/`, which starts an import by following `agent/conventions.md` and repeats none of its rules; verify every file, section and command it names exists

## 3. The openbook command

- [x] 3.1 Implement front matter, link and verse-block parsing in `internal/`, recognising every link and tag form Obsidian can write (wikilinks, embeds, heading links, Markdown links, tags); verify with unit tests over the example fixtures
- [x] 3.2 Implement `openbook check` to report missing required properties, unknown properties, stored inverses, spouses who disagree, duplicate note names, malformed verse blocks, links to verses that do not exist in an imported chapter, and link or tag forms the conventions do not use; verify with unit tests where each rule has a passing and a failing fixture
- [x] 3.3 Document how to run `openbook check` in `agent/conventions.md`; verify the documented command runs as written against the fixtures
- [x] 3.4 Implement `openbook fetch` to download every source into `tmp/` and record each file's download date and SHA-256 checksum; verify a second run records the same checksums when the sources are unchanged
- [x] 3.5 Implement readers in `internal/` for `bsb.txt`, TIPNR, Theographic Bible Metadata, OpenBible.info cross-references and OpenBible.info geocoding; verify with unit tests over short excerpts of each file kept in `testdata/`
- [x] 3.6 Implement `openbook import <chapter>` to gather what the sources say about one chapter into `tmp/briefs/<book>-<chapter>.md`: each verse's text, names with their identification in each source, and cross-references, then each entity's facts and candidate locations; verify on the source excerpts that the brief holds every record for the chapter and nothing else, that a chapter no source mentions gives a brief of verses only, and that a second run gives the same brief
- [x] 3.7 Implement `openbook write <chapter>` to write the chapter note and its annotation notes from the sources, gathered with the same lookup as `import`, and the decisions file `agent/decisions/<book>-<chapter>.yaml`, finding existing notes by source ID, keeping note bodies, and listing anything in the brief no decision covers; verify on the source excerpts that the verse text matches the BSB word for word, that the output passes `openbook check`, and that a second run changes nothing
- [x] 3.8 Slim `agent/conventions.md` to what needs judgement (ambiguous names and qualifiers, divine names, conflicts and gaps, the report, review and re-runs), the property table, the decisions file's format, and short pointers to `openbook import`, `openbook write` and `openbook check` for everything they gather, write or enforce; verify each vault-model and chapter-import requirement is still covered by the document or the commands
- [x] 3.9 Keep each cross-reference's score in the chapter note, show it in the site's markers with a short explanation, and have `openbook check` report a cross-reference without one; verify with unit tests, including a negative score
- [x] 3.10 Have `openbook write` record `chronology: traditional` in every note with a date, and `openbook check` report a date without it and it without a date; verify with unit tests
- [x] 3.11 Let a decision give an entity more than one Theographic record, so that what Theographic says of either record reaches the one note, such as Theographic's separate records for Babel and Babylon; verify with a unit test, and that writing Genesis 11 again gives the Tower of Babel the location Babylon and lists nothing undecided
- [x] 3.12 Have `openbook write` also list the facts left blank in the chapter's notes; verify with a unit test and by running it on Genesis 11

## 4. Reading site

- [x] 4.1 Build the in-memory graph in `internal/` from the whole vault, reusing the parsing from 3.1, and derive children, siblings, group members, appearances, events per person and place, and event and period order; verify with unit tests for each derived relationship
- [x] 4.2 Implement `openbook site` to write one plain Markdown page per chapter into `site/src/pages/`, with wikilinks converted to links at the folder-based addresses, verses as numbered paragraphs without block IDs, and previous and next links; replace the placeholder page and ignore `site/src/pages/` in git; verify with Go tests over the example fixtures that the output contains no HTML
- [x] 4.3 Add the chapter layout using only Astro's standard features; verify the fixture chapter renders with block IDs hidden and links working, that it follows the system's light or dark setting, and that `site/` has no custom loader, Markdown plugin or integration
- [x] 4.4 Add subtle link styling by address in CSS and a toggle per annotation type in a small script; verify switching off places leaves people and groups marked
- [x] 4.5 Have `openbook site` place event, period and cross-reference links in the verses they concern, and style them into the margin in CSS, covered by the toggles; verify an event spanning verses 1–5 shows its marker there
- [x] 4.6 Have `openbook site` write one entry page per annotation, with labelled stored and derived relationships, dates labelled as traditional chronology, the note's text, appearances and sources, and add the entry layout; verify the fixture person page lists derived children and siblings
- [x] 4.7 **Won't do:** ~~Add the side panel script that loads an entry page and shows it beside the passage, replacing its content on the next click, and the script that gives each verse its `v<number>` ID; verify the text stays visible with the panel open and a link to a verse lands on it~~ Beside the passage an entry is too cramped, and over it the passage is hidden, so names open the entry's page instead. The script that gives each verse its ID is done
- [x] 4.8 Have `openbook site` write the genealogy tree as nested lists in person entries, and add the script that makes them expandable up and down; verify it shows the fixture family across three generations
- [x] 4.9 Have `openbook site` write the timeline in event and period entries as an ordered list, sorted by date and then by `follows`, its dates labelled as traditional chronology; verify an undated event appears after the dated event it follows
- [x] 4.10 **Won't do:** ~~Add the expand control for the tree and timeline using `<dialog>`; verify closing it returns to the passage with the panel open~~ It gave the tree and timeline more room than the side panel, which 4.7 dropped; the entry's page has that room
- [x] 4.11 Have `openbook site` write the credits page from `CREDITS.md`; verify every source appears
- [x] 4.12 Make `just run` and `just build` run `openbook site` before Astro; verify the site builds with no network access, by building with networking disabled
- [x] 4.13 Gather each verse's markers into one compact margin note that shows its highest-scored cross-references and opens the full list, with scores, on request, and set the verse text apart from it; verify with Go tests for the generated lists, and in a browser with three real chapters that each note starts beside its verse and that Esc and a click outside close the list
- [x] 4.14 Add a map to the page of each place with coordinates, opened over the page (the layout, script and landmarks are done), and have `openbook site` write the coordinates, certainty and link it needs, and show OpenBible.info's confidence in the coordinates beside it; verify in a browser that nothing outside is contacted until the map is opened

## 5. Pilot chapter

- [x] 5.1 Import the pilot chapter (Genesis 11 suggested) with the `add-chapter` skill: running `openbook fetch` and `openbook import`, then having the agent record its decisions from the brief by following `agent/conventions.md` and run `openbook write`; verify the chapter note and its annotation notes are created and the report lists conflicts and gaps with their sources
- [x] 5.2 Run `openbook check` on the result; verify it reports no errors
- [x] 5.3 Review the import as one change, settle the reported conflicts by correcting decisions and running `openbook write` again, and commit; verify the commit contains the chapter, its notes, its decisions file and its report
- [x] 5.4 Re-run the pilot import; verify the accepted corrections remain and no duplicate notes are created
- [x] 5.5 Update `agent/conventions.md` with what the pilot showed, and add to `openbook check` any mistake the agent made that a rule can catch; verify a re-run follows the updated conventions

## 6. Integration

- [x] 6.1 Open `vault/` in Obsidian after the pilot; verify verse links, name links, aliases and backlinks work, and cross-references to unimported chapters show as unresolved
- [x] 6.2 Build and serve the site from the pilot vault; verify the chapter page, toggles, margin markers, ~~side panel,~~ tree, timeline and credits work with real data

## Workflow follow-up

- Archive the change after the pilot has been reviewed and accepted.
