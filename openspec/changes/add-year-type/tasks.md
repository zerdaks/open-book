# Tasks

## 1. Years

- [x] 1.1 Add `Year` to `internal/model`, with its `String` method; verify with `just lint` and a test of a year BC, a year AD and 0
- [x] 1.2 Use `Year` for every date on `Person`, `Event` and `Period`, for what their `Year` methods return, and where `internal/notes` compares them; verify with `just lint` and `just test`, including the tests that refuse a death before a birth and an end before a start
- [x] 1.3 Make `Born` and `Died` on `Person` in `internal/pages` text, from `Year`'s `String`; verify with `just lint` and its test, and by comparing the dates of all 16 people in `vault/` once with today's pages
