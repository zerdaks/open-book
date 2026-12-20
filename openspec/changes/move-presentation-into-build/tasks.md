# Tasks

## 1. Verse IDs

- [x] 1.1 In `internal/site/site.go`, write ` {#vN}` after each numbered verse and add `{` and `}` to `markdownSpecial`; verify with `site_test.go` cases for a verse, a verse with a highlight, an unnumbered verse and text with braces
- [x] 1.2 In `site/astro.config.mjs`, pass `features: { attributes: true }` to `satteri`
- [x] 1.3 Delete `site/src/scripts/verses.ts`, `site/src/lib/verse.ts` and `site/src/lib/verse.test.ts`, and the import in `site/src/layouts/Chapter.astro`; verify with `just lint` and `just test`
- [ ] 1.4 Run `just run` with scripts off and open `/bible/genesis/11/#v12`: the page opens on verse 12, and every verse paragraph has its ID

## 2. Page type

- [x] 2.1 In `internal/site/entry.go` and `internal/site/lists.go`, write `type`, the note's folder, into the front matter; verify with cases in `entry_test.go` and `lists_test.go`
- [x] 2.2 In `site/src/layouts/Entry.astro` and `site/src/layouts/List.astro`, read `frontmatter.type` instead of the address; verify with `just lint`
- [x] 2.3 Run `just run`: a place, a person and the events list keep their colours, and an entry's header still links to its list

## 3. Undated events

- [ ] 3.1 In `internal/graph/graph.go`, remove `years()` and place notes as the design's three steps; make `Year` return only a note's own year; update `TestTimeline` so "before" moves under the undated notes, and add a case for a chain of undated notes after a dated one
- [ ] 3.2 Verify `internal/site/lists_test.go` files an undated event after the one it follows under that event's century only when it follows it, and one that follows nothing under "Undated"
- [ ] 3.3 Run `just build`, and verify the events and periods lists are unchanged
