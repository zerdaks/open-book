# Tasks

## 1. Read the links

- [x] 1.1 In `internal/sources`, give `TheographicPlace` the OpenBible.info ID from `openBibleUri`, and give `AncientPlace` its `linked_data` TIPNR names (`s3b25cf`) and Wikidata IDs (`s7cc8b2`), as `id` or `ids`; verify with `readers_test.go` on Haran's records in `testdata`
- [x] 1.2 Add a TIPNR lookup that matches a linked name exactly, or else to the one unique name equal once its hyphen part is dropped, and to nothing otherwise; verify with tests of `Haran@Gen.11.31`, a name with two matches, and one with none

## 2. Fill a place's IDs

- [x] 2.1 In `internal/write`, fill a place's `openbible`, `tipnr` and `wikidata` from the links when its decision leaves them out, and mark the place undecided when the links give several values; verify with `write_test.go` cases for one link, two links and none
- [x] 2.2 List a decision that equals its linked value as redundant, and one that differs as an override, in `just write`'s output; verify with tests of each, and that the exit code follows today's rules
- [x] 2.3 Show each place's linked IDs in the brief from `internal/brief`; verify with `brief_test.go`

## 3. The agent

- [x] 3.1 Update `agent/conventions.md`: a place's IDs come from the links, the agent checks each linked Wikidata item describes the ancient place, and every override goes under Settled; update the descriptions in `internal/write/decisions.yaml` to match; verify with `just lint`
- [x] 3.2 Run `just write genesis-11`; remove the redundant IDs from `agent/decisions/genesis-11.yaml`, keep Babylon's `openbible`, Bethel's `tipnr` and Haran's `wikidata`, decide Shinar's `tipnr`, and record each in `agent/reports/genesis-11.md`; verify that `git diff vault/` shows no note changes, except Shinar's `tipnr_id` if the link is accepted

## 4. Integration

- [x] 4.1 Run `just check`, `just lint`, `just test` and `just build`; verify each passes
