# Tasks

## 1. Periods get participants

- [x] 1.1 In `internal/vault/notes.yaml`, store `participant` in `[event, period]`; verify with `go test ./internal/vault/...` and a check test of a period note holding `participant`
- [x] 1.2 In `event()` in `internal/write/annotation.go`, write `participant` for a period as for an event, through `f.many`; verify with a `write_test.go` case where a period's Theographic record lists a person a decision names, and one it does not, which is listed as undecided

## 2. The vault

- [x] 2.1 Run `just write genesis-11`; name Pharaoh in `agent/decisions/genesis-11.yaml` for the Sojourn and run it again until only conflicts are left; verify that each of the ten lifetimes links to its person and the Sojourn to Abraham, Sarah, Lot and Pharaoh
- [x] 2.2 Record Pharaoh's decision in `agent/reports/genesis-11.md`; verify by reading the report

## 3. Integration

- [x] 3.1 Run `just check`, `just lint`, `just test` and `just build`; verify that Abraham's page lists "Lifetime of Abraham" under Events and that the lifetime's page lists Abraham under Participants
