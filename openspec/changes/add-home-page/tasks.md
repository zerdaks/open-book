# Tasks

## 1. Home page

- [x] 1.1 Make `Book.Slug` public in `internal/bible`; verify that its tests pass
- [x] 1.2 Add `internal/pages` with `Home` and `NewHome`, and its rule in `.golangci.yml`; verify with `just lint` and a test that Genesis 2, Genesis 11 and Exodus 1 come in Bible order with their links, that each count is right, and that no chapters gives an empty list, not nil
- [x] 1.3 Compare `NewHome` for `vault/` once with today's home page; verify that the chapters, links and counts are the same
