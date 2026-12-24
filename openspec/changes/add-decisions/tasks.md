# Tasks

## 1. One file

- [x] 1.1 In `internal/decision`, rename `Chapter` to `Decision`, move the validator's rules into `decisions.schema.yaml`, take `go-playground/validator` out of the package and its rule in `.golangci.yml`, and refuse an event whose `verses` run backwards or span two books; verify with `just lint` and `just test`, with every test of what is refused today kept, and a test of `verses` that run backwards within a chapter and across chapters, that span two books, and that are allowed

## 2. Every file

- [x] 2.1 Add `internal/decisions` with `Decisions` and `Load`, and add the package to `.golangci.yml`; verify with `just lint` and `just test`, with a test of two chapters, one of them empty, and of what is refused: a bad file, a file that isn't named after a chapter, a name that makes no file name, a name decided in two chapters, and two names of different types that make the same file name
- [x] 2.2 Add `Check` with its six rules, one function each; verify with `just lint` and `just test`, with a test per rule in which one entry breaks it, for rule 1 with each of its four IDs, and a test of what the rules allow: a group and a place with one `tipnr_id`, a link to `~`, an ID skipped in some verses, and a spouse with no choice or no entry

## 3. The real decisions

- [x] 3.1 Load and check `agent/decisions` once; verify that there are no problems, and that it has 28 people, 10 places, 1 group, 21 events, 11 periods, 72 links in 25 verses and 7 skipped IDs
