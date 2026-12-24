# Tasks

## 1. Load a decisions file

- [x] 1.1 Add `internal/decision` with its copy of `decisions.schema.yaml`, which holds its four value types and refuses an empty link name, the structs, `LoadSchema` and `Load`, and add the package to `.golangci.yml`, with no other package of the repo allowed; verify with `just lint` and `just test`, with a test per type of entry that fills every field, one Theographic ID and a list of them, one passage and a list of them, an empty `choose` list, a link to `~`, an ID skipped everywhere and in some verses, an empty file, and files that are refused: an unknown field, a value in the wrong form, a verse number of 0, a link to `""`, a property that cannot be chosen, too many values for one that can and a repeated value
- [x] 1.2 Load `agent/decisions/genesis-11.yaml` once and compare it with the file; verify that every field and value is there, in 28 people, 10 places, 1 group, 21 events, 11 periods, 72 links in 25 verses and 7 skipped IDs
