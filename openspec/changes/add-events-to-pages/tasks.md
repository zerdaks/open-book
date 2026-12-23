# Tasks

## 1. Events and periods of people and groups

- [x] 1.1 Add `EventsOf` and `PeriodsOf` to `internal/notes`; verify with `just lint` and tests of their order, a group that took part in an event and a period, and someone with none
- [x] 1.2 Add `Events` and `Periods` to `Person` and `Group` in `internal/pages`; verify with `just lint` and tests of a person and a group with an event and a period, and that the lists are empty, not nil, for those with none
- [x] 1.3 Compare the events and periods of the 16 people and the group in `vault/` once with today's pages; verify that the names, links and order are the same in each list
