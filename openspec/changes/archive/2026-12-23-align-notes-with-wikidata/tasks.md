# Tasks

Each "Decide" task is settled with the user and recorded under "Decided" in design.md
before the tasks after it start. Each fix's last task verifies with `just lint`,
`just test` and `just check`.

## 1. Nesting, with Shinar

- Won't fix: 1.1 Decide the nested form of a qualifier and a reference in a note's YAML, which statement each `certainty` and `chronology` qualifies, including Abraham's dates, and how Shinar's doubt is stated; verify that design.md records it
- Won't fix: 1.2 Teach the schemas, the loader and `just check` nested qualifiers and references; verify with `schemas_test.go` and `check_test.go` cases for a nested `certainty`, `chronology` and `sources`
- Won't fix: 1.3 Have the writer nest `certainty`, `chronology` and `sources` as decided, state Shinar's doubt as decided, and run `just write` for each imported chapter; verify with `write_test.go` and the vault's diff
- Won't fix: 1.4 Update the readers of the moved properties in `internal/site`, `internal/graph` and `internal/brief`, and `agent/conventions.md`; remove the scope `x-gap`s of `certainty`, `chronology` and `sources`; verify as above and that the site shows certainty and sources as before
- [x] 1.5 Decide how Shinar's doubt is stated as a flat property, record it in design.md, and build it: schema, writer, `just write`, readers; verify with `just lint`, `just test` and `just check`

## 11. `decisions.yaml` and `borders.yaml` as JSON Schema

- [x] 11.1 Replace `internal/write/decisions.yaml` with a JSON Schema in YAML, and have `just write` validate each decisions file against it with the same library; verify with `internal/write` tests and that every file in `agent/decisions` passes
- [x] 11.2 Replace `internal/borders/borders.yaml` the same way for `just borders`; verify with `internal/borders` tests and that every file in `agent/borders` passes
