# Tasks

## 1. Text of each mention

- [x] 1.1 Add `Parts` to `Verse` in `internal/model`, and remove `Replace` and its test; verify with `just lint` and a test of a verse with text around its links, one that starts and ends with a link, one with no link, and one with a highlight that has a link in it
- [ ] 1.2 Return each verse with its link from `Mentions` in `internal/notes`, and add the text to the mentions of `Person`, `Place` and `Group` in `internal/pages`; verify with `just lint` and `just test`, with a test of each page, of a verse that names someone twice and someone else once, and of a page with no mentions, whose list is empty, not nil
- [ ] 1.3 Compare the 65 mentions of the 22 people, places and groups in `vault/` once with today's pages; verify that the links, the text and the names in bold are the same
