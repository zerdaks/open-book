# Tasks

## 1. Move the schemas

- [x] 1.1 Create `internal/model`, move the eight `*.schema.yaml` files there with `git mv`, embed them as `SchemaFiles`, have `internal/vault` read them from it, and add `internal/model` to the `depguard` and `tagliatelle` rules in `.golangci.yml`; verify with `just lint`, `just test` and that `just check` still reports no problems
- [x] 1.2 Give the schemas' new location in `agent/conventions.md`, the comment in `internal/write/decisions.schema.yaml`, and the open changes `align-notes-with-wikidata` and `add-map-layer`; verify that no file outside `openspec/changes/archive` and `docs/improve.md` places a note schema in `internal/vault`

## 2. The schemas' structs

- [x] 2.1 Add a struct per schema file, with its properties or value types as named fields, and a loader that refuses unknown keys, missing keys and a file that does not compile; verify with a test that all eight files load

## 3. The note structs

- [x] 3.1 Add the seven note structs; verify with `just lint` and that every note in `vault/` loads into its struct
- [x] 3.2 Add the note loader, which validates front matter against its schema, fills its struct and then compares its fields; verify with a test that the same father and mother, a death before a birth and an end before a start are refused
- [x] 3.3 Add full test notes in `internal/model/testdata`, two each for events and periods; verify with a test per note type that its notes load without an error

## 4. Integration

- [x] 4.1 Verify with `just lint`, `just test`, `just check` and `just build`, and that `vault/` is unchanged
