# Tasks

## 1. The notes schema

- [x] 1.1 Write `internal/vault/notes.yaml` from `agent/schemas/notes.md` and the tables in `internal/vault/check.go`: the naming comment, the forms, and every property with its note types, requirement, form, Wikidata ID, derived names and description; verify every property of both sources is in it, with the same types and form
- [x] 1.2 In `internal/vault`, embed the schema and load it into the `properties` map, and build `inverses` and `dateProperties` from it, failing on an unknown form or a missing key; verify with tests for the real file and for each malformed case
- [x] 1.3 Make the check use the loaded schema; verify `just check` reports nothing on the vault and that every existing `check_test.go` case passes with the same messages
- [x] 1.4 Delete the Go tables the schema replaces and `agent/schemas/notes.md`, and point `agent/conventions.md`, the `/add-chapter` skill and the comments in `internal/write`, `internal/brief` and `internal/vault` to `internal/vault/notes.yaml`; verify `just lint` and that no file mentions `notes.md`

## 2. The decisions schema

- [ ] 2.1 Write `internal/write/decisions.yaml`, replacing `agent/schemas/decisions.yaml`, as a schema of the decisions file: sections, fields with the sections that may have them and their forms, allowed values, the theographic-or-tipnr rule, and descriptions, taking every rule of form from "The decisions file" in `agent/conventions.md`; verify it covers every shape check in `checkEntities` and `skipped`, and every rule of form in that section
- [ ] 2.2 In `internal/write`, check each decided entity against the schema in place of those shape checks, and each `choose` key against the properties `notes.yaml` gives its note type; verify every existing `TestChapter_Errors` and `TestReadDecisions_Errors` case gives the same message, with new cases for a choice its type may not store
- [ ] 2.3 Check `theographic` IDs against the `record_ids` form and `tipnr` against the `tipnr_id` form; verify with `TestChapter_Errors` cases for each, and that `just write genesis-11` still passes
- [ ] 2.4 Shrink "The decisions file" in `agent/conventions.md` to a pointer to the schema and its judgements: when to choose, what counts as a period, which entities to name and when to skip; verify each rule removed is a form or description in `decisions.yaml`
- [ ] 2.5 Embed the schema in `internal/write`, delete `agent/schemas/decisions.yaml`, and point the comment on `file` in `decisions.go`, the conventions and the `/add-chapter` skill to `internal/write/decisions.yaml`; verify `just write genesis-11` changes nothing and `just test` passes

## Workflow follow-up

- Build `add-map-layer`'s border notes and `internal/borders/borders.yaml` in this form.
- Archive the change after review.
