# Tasks

## 1. Years

- [x] 1.1 Add `Year` to `internal/model`, with its `String` method; verify with `just lint` and a test of a year BC, a year AD and 0
- [x] 1.2 Use `Year` for every date on `Person`, `Event` and `Period`, for what their `Year` methods return, and where `internal/notes` compares them; verify with `just lint` and `just test`, including the tests that refuse a death before a birth and an end before a start

## 2. Facts

- [ ] 2.1 Add `Fact` to `internal/pages` and replace the fields of `Person` from `Born` to `Certainty` with `Facts`, labelled from the `model.PersonSchema` that `NewPerson` now takes, and with dates worded by `Year`'s `String`, and remove `maybeLink` if nothing uses it; verify with `just lint` and a test, with the real schemas, of a person with every fact, in order, and of one with none, whose list is empty, not nil
- [ ] 2.2 Compare `NewPerson` for all 16 people in `vault/` once with today's pages, written fresh by `go run ./cmd/site`; verify that the labels, text, notes, links and order of the facts are the same, and that names, mentions and sources still are
