# Tasks

## 1. Shared names in the sources

- [x] 1.1 In `internal/sources`, index TIPNR entities by unified name, ignoring kind; verify with tests for Aphek (three entities), Canaan (a place and a person) and `Abram|Abraham` (one entity)

## 2. The brief

- [x] 2.1 In `internal/brief`, add each TIPNR record's other entities of the same name, and render them as "shares its name with" with their descriptions; verify with `brief_test.go` cases for a shared and an unshared name
- [x] 2.2 Run `just import genesis-11` and verify the brief lists the other Shelahs, Ebers, Milcahs, Terahs, Canaans and Urs

## 3. Refusing a bare shared name

- [x] 3.1 In `internal/write`, stop with a decision error when a person, place or group has a `tipnr`, no qualifier, and a name the index gives another entity; verify with `write_test.go` cases for a bare shared name, a qualified one and an unshared one

## 4. Migrating Genesis 11

- [x] 4.1 Run `just write genesis-11`, give every refused name a qualifier in `agent/decisions/genesis-11.yaml` by the conventions' order of preference, and run it again; verify the notes are renamed, every link to them follows, and `just check` reports nothing
- [x] 4.2 Update `agent/reports/genesis-11.md` with the new names, and verify the report names no old one

## 5. Removing renames

- [x] 5.1 In `internal/write`, remove the `renamed` map, the rename branch of `entitiesToWrite`, `listStaleChapters`, and `Result.Removed` with its use in `cmd/openbook/main.go`, and stop when an entity's note exists under another name; verify by replacing the rename tests in `write_test.go` with a test of that refusal, and that `just write genesis-11` changes nothing
- [x] 5.2 Rewrite "Names and qualifiers" in `agent/conventions.md`: qualify on first import when the brief lists a shared name, and correct a note's name with Obsidian's rename; verify no other section of the conventions mentions renaming

## Workflow follow-up

- When `establish-open-book` is archived, make "Note names are plain and unique" say "in the sources", not "in the vault".
- Archive the change after review.
