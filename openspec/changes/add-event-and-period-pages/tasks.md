# Tasks

## 1. Pages of events and periods

- [x] 1.1 Add `PartsOf`, `EventsFollowing`, `PeriodsFollowing` and `EventsIn` to `internal/notes`; verify with `just lint` and a test of each, with its order and a note that has none
- [x] 1.2 Add `Event` and `NewEvent` to `internal/pages`, and leave out the address of a verse whose chapter is not in the vault, on the pages of events and places, and make each verse of a border its own link; verify with `just lint` and tests of an event with every fact, the first event, the last event, an event with more than three on each side, a participant that is a person, a group and one with no note, and a verse and a border with and without the chapter
- [ ] 1.3 Add `Period` and `NewPeriod` to `internal/pages`; verify with `just lint` and a test of a period with every fact and of one with only what a note must have, whose lists are empty, not nil
- [ ] 1.4 Compare the 20 events and 11 periods in `vault/` once with today's pages; verify that the facts, names, links, order and timelines are the same
