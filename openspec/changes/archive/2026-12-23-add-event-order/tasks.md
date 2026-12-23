# Tasks

## 1. Order of events

- [x] 1.1 Require `verses` in the event schema, and give the made-up events in the tests one; verify with `just lint`, `just test`, a test that an event without verses is refused, and `just check`
- [x] 1.2 Add `EventsInOrder` and `PeriodsInOrder` to `internal/notes`, with one shared sort; verify with `just lint` and a test of different years, the same year, the same year and verse, no year, a year in AD, and, in the shared sort, an event and a period in the same year
- [x] 1.3 Compare the order of the 20 events and 11 periods in `vault/` once with today's site; verify that it is the same
