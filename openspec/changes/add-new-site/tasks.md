# Tasks

One pull request, with one commit for each numbered group. "Matches" means the same text,
links, addresses and looks as `master`, for the vault and the made-up one, but for the eight
differences in proposal.md. `just lint` and `just test` pass for every commit. Each page's
commit also removes what only its old version needed.

## 1. Data

- [x] 1.1 Rewrite `cmd/site` to check the vault and write a JSON file for each page, and `places.json`; verify with tests for a made-up vault, a vault with a problem and a deleted note, and that `places.json` holds the same data as before
- [x] 1.2 Delete `internal/site` and `internal/graph`; verify that nothing outside `openspec/` mentions them
- [x] 1.3 Write the comparison script and the made-up vault in `tmp/compare/`; verify that it reports a text, a link and an address changed on purpose

## 2. Home

- [x] 2.1 Add the home page; verify that it matches, and with an empty vault too

## 3. Lists

- [x] 3.1 Add the lists of people, places and groups, with search and sorting; verify that they match
- [x] 3.2 Add the lists of events and periods, with parts inside their bigger events; verify that they match

## 4. Chapter

- [ ] 4.1 Add the chapter page: verses, links, highlights, and the previous and next chapters; verify that it matches apart from the margin, and that a verse with no text says so

## 5. Chapter margin

- [ ] 5.1 Add each verse's periods, events and related verses to `ChapterPage`; verify with tests of a range, a passage in two parts, a period with several events, and a related verse whose chapter is not in the vault
- [ ] 5.2 Show the margin, the full list behind "+12", and the show and hide buttons; verify that it matches, and that hidden kinds stay hidden on the next page

## 6. Person

- [ ] 6.1 Add the person page, with the family tree and its folds; verify that it matches

## 7. Place

- [ ] 7.1 Give `Place` in `internal/pages` the one type that the map's bar shows; verify with tests of a settlement among other types, a region, another type, and only "special"
- [ ] 7.2 Add the place page and its map; verify that it matches, that the map's buttons work, and that a region shows its borders

## 8. Group

- [ ] 8.1 Add the group page; verify that it matches

## 9. Event and period

- [ ] 9.1 Add the event and period pages, with their timelines; verify that they match

## 10. Credits and the sitemap

- [ ] 10.1 Add the credits page, and list every page in `sitemap.xml`; verify that both match

## 11. Finish

- [ ] 11.1 Delete the layouts, styles, scripts, settings and comments that no page uses any more; verify that `just run` and `just build` work
- [ ] 11.2 Compare every page with `master`; verify that only the eight differences remain

## Workflow follow-up

- After the merge, check the live site: home, Genesis 11, a person, a map and dark mode.
- Archive the change after review.
