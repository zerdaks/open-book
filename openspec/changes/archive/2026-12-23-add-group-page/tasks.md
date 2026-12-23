# Tasks

## 1. Group page

- [x] 1.1 Add `Members` and `Subgroups` to `internal/notes`; verify with `just lint` and a test of the order of each, including a member with no date of birth, of a member of a subgroup, who is left out, and of a group with neither
- [x] 1.2 Add `Group` and `NewGroup` to `internal/pages`; verify with `just lint` and a test of a group with every property, including a larger group with no note yet, and of one with only a name and sources, whose lists are empty, not nil
- [x] 1.3 Compare `NewGroup` for every group in `vault/` once with today's pages; verify that the names, links, certainty, mentions and sources are the same
