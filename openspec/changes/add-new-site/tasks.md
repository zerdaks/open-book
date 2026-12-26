# Tasks

It is all one pull request, with one commit for each numbered group. "Matches the old site"
means the same text, links, addresses and looks, but for the eight differences in proposal.md.
`just lint` and `just test` pass for every commit.

## 1. Data

- [ ] 1.1 Add `cmd/pages`, which checks the vault and writes a JSON file for each page, and `places.json`; verify with tests for a made-up vault, a vault with a problem and a deleted note, and that `places.json` holds the same data as the old site's
- [ ] 1.2 Ignore the written files in `.gitignore`; verify that `git status` is clean after a run
- [ ] 1.3 Add the comparison script and the made-up vault in `compare/`; verify that the made-up vault passes `Check`, that its `places.json` matches the old site's, and that the script reports a text, a link and an address changed on purpose

## 2. Frame

- [ ] 2.1 Create `new-site/` with the header, footer, fonts, colours, dark mode and tags for search engines; verify on an empty page that they match the old site, and that dark mode is remembered
- [ ] 2.2 Add `new-site/` to `just install`, `update`, `lint` and `test` and to CI, and add `just run-new` and `just build-new`; verify that each works and `just build` still builds the old site

## 3. Home

- [ ] 3.1 Add the home page; verify that it matches the old site, and with an empty vault too

## 4. Lists

- [ ] 4.1 Add the lists of people, places and groups, with search and sorting; verify that they match the old site, with scripts and without
- [ ] 4.2 Add the lists of events and periods, with parts inside their bigger events; verify the same, and with nested events from the made-up vault

## 5. Chapter

- [ ] 5.1 Add the chapter page: verses, links, highlights, and the previous and next chapters; verify that Genesis 11 matches the old site apart from the margin, and that a verse with no text says so

## 6. Chapter margin

- [ ] 6.1 Add each verse's periods, events and related verses to `ChapterPage`; verify with tests of a range, a passage in two parts, a period with several events, and a related verse whose chapter is not in the vault
- [ ] 6.2 Show the margin, the full list behind "+12", and the show and hide buttons; verify that Genesis 11 matches the old site, wide and narrow, and that hidden kinds stay hidden on the next page

## 7. Person

- [ ] 7.1 Add the person page, with the family tree and its folds; verify that all 16 match the old site

## 8. Place

- [ ] 8.1 Give `Place` in `internal/pages` the one type that the map's bar shows; verify with tests of a settlement among other types, a region, another type, and only "special"
- [ ] 8.2 Add the place page and its map; verify that all 5 match the old site, that the map's buttons work, and that a region from the made-up vault shows its borders

## 9. Group

- [ ] 9.1 Add the group page; verify that Chaldeans matches the old site, and a made-up group with subgroups and events

## 10. Event and period

- [ ] 10.1 Add the event and period pages, with their timelines; verify that all 20 events and 11 periods match the old site

## 11. Credits, privacy and the sitemap

- [ ] 11.1 Add the credits and privacy pages, `sitemap.xml` and `robots.txt`; verify that they match the old site, and that the sitemap lists every page

## 12. Switch

- [ ] 12.1 Compare every page of both sites, for the vault and for the made-up one; verify that only the eight differences remain
- [ ] 12.2 Delete `site/`, `cmd/site`, `internal/site`, `internal/graph` and `compare/`, rename `new-site/` to `site/`, and update `justfile`, CI, `.gitignore` and `.golangci.yml`; verify that `just run`, `just build` and `just check` work, and that nothing mentions the deleted code outside `openspec/`

## Workflow follow-up

- After the merge, check the live site: home, Genesis 11, a person, a map and dark mode.
- Archive the change after review.
