# Tasks

## 1. Family tree

- [x] 1.1 Have `Check` in `internal/notes` refuse someone who is their own ancestor; verify with `just lint` and a test of someone who is their own father, a longer loop, a loop through a mother, and someone reached through both parents, who passes, and that the notes in `vault/` pass
- [x] 1.2 Add `FamilyTree` to `internal/notes`, beside `Children`; verify with `just lint` and a test with made-up people of a line through the mother, someone reached through both parents, and an ancestor with no note
- [ ] 1.3 Add the tree to `Person` in `internal/pages`; verify with `just lint` and a test, including that both lists are empty, not nil, for someone with no family
- [ ] 1.4 Compare the tree of every person in `vault/` once with today's pages; verify that the names, links, order and nesting are the same
