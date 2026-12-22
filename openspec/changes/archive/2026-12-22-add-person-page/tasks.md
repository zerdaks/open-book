# Tasks

## 1. Person page

- [x] 1.1 Add `Link` to `internal/pages`, with its name made from the link when there is no note; verify with `just lint` and a test of a link with a note, one without, and the words that stay lowercase
- [x] 1.2 Add `Person` and `NewPerson`; verify with `just lint` and a test of a person with every property, and of one with only a name and sources, whose lists are empty, not nil
- [x] 1.3 Compare `NewPerson` for every person in `vault/` once with today's pages; verify that the names, dates, links, certainty and sources are the same
