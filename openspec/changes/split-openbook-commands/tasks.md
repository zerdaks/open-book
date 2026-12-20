# Tasks

## 1. Shared code in internal

- [ ] 1.1 Move `cmd/openbook/inconsistencies.yaml` to `internal/sources/`, embedded there, and add `sources.LoadChecked`, which loads the library with it and names the file in its errors; move `TestInconsistenciesFile` to `internal/sources`, point `openbook`'s `gather` at the new loader, and update the path in `internal/brief/brief.go`'s message; verify with `just test` and `just lint`
- [ ] 1.2 Add `internal/write/save.go` with `Save`, moved from `openbook`'s `updateNotes`, and `Remove`, and use `Save` in `openbook write`; verify with `just test`, including a test of `Remove`

## 2. One command per recipe

Each task moves one subcommand out of `cmd/openbook`, removes its case there, points its `just` recipe at the new program, and moves its tests.

- [ ] 2.1 Add `cmd/check/main.go`, with its documentation comment, and its tests from `main_test.go`, including a usage case; verify with `just test` and `just check` (54 notes, no problems)
- [ ] 2.2 Add `cmd/fetch/main.go`, whose `run` takes the HTTP client, clock and file list, and its tests; change the "run openbook fetch" message in `internal/sources/library.go` to "run just fetch"; verify with `just test` and that `just --list` still shows `fetch`
- [ ] 2.3 Add `cmd/import/main.go`, whose `run` takes the folders and an inconsistencies reader, with `writeIn`, and its tests; change the brief's first line in `internal/brief/render.go` to name `just import`; verify with `just test` and that `just import genesis-11` writes the same brief except that line
- [ ] 2.4 Add `cmd/write/main.go`, using `sources.LoadChecked` and `write.Save`, and its tests; verify with `just test` and that `just write genesis-11` leaves every note unchanged
- [ ] 2.5 Add `cmd/site/main.go`, with `writePages` and `removeMarkdown`, and its tests; verify with `just test` and that `just build` writes the same pages

## 3. Remove openbook

- [ ] 3.1 Delete `cmd/openbook/`; verify that `grep -rn "cmd/openbook" --exclude-dir=node_modules --exclude-dir=openspec .` finds only `docs/improve.md`, and that `just lint` passes
- [ ] 3.2 Replace `openbook <subcommand>` with the `just` recipe in `README.md`, `agent/conventions.md` (pointing to each command's own `main.go`), `internal/vault/notes.yaml`, `internal/write/decisions.yaml`, `internal/sources/testdata/README.md`, `.gitignore`, `site/.prettierignore`, `site/astro.config.mjs`, and `site/src/pages/sitemap.xml.ts`; verify that `grep -rn "openbook " --exclude-dir=node_modules --exclude-dir=openspec .` finds only `docs/improve.md`

## 4. Integration

- [ ] 4.1 Run `just fetch`, `just import genesis-11`, `just write genesis-11`, `just check` and `just build` in order, and verify each prints what it did before, with exit codes unchanged, and that `git status` shows no change to `vault/` or `site/src/pages/`

## Workflow follow-up

- Archive the change after review.
