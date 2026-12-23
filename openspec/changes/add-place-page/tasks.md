# Tasks

## 1. Page of a place

- [x] 1.1 Add `PlacesIn`, `BornIn`, `DiedIn` and `EventsAt` to `internal/notes`; verify with `just lint` and a test of each, with its order and a place that has none
- [x] 1.2 Add `Place` and `NewPlace` to `internal/pages`; verify with `just lint` and a test of a place with every fact and of one with only what a note must have, whose lists are empty, not nil
- [x] 1.3 Compare the five places in `vault/` once with today's pages; verify that the facts, names, links and order are the same, and the types too, but for Ur, which has both of its types
