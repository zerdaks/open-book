# Tasks

## 1. Lists of events and periods

- [x] 1.1 Add `Century` to `Year`, and `When` to `Event` and `Period`, in `internal/model`; verify with `just lint` and tests of 2000 BC, 2001 BC, AD 100, AD 101, no date, the endings of the 1st, 2nd, 3rd, 11th, 12th, 13th, 21st, 22nd and 23rd centuries, and one year, a start and an end, and no date
- [x] 1.2 Add `NewEvents` and `NewPeriods` to `internal/pages`; verify with `just lint` and a test of two entries in one century, two centuries, and an undated event, and that `Centuries` is empty, not nil, when there are no notes
- [x] 1.3 Compare the 20 events and 11 periods in `vault/` once with today's pages; verify that the headings, dates, names, links and order are the same, and that every note's chronology is traditional
