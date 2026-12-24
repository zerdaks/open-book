# Proposal

## Why

The new writer needs the agent's decisions as structs, checked on load, as notes are.

## What Changes

- A new package, `internal/decision`, loads one decisions file, such as
  `agent/decisions/genesis-11.yaml`, into structs.
- It checks the file against its own copy of `decisions.schema.yaml` first, as `internal/model`
  does with notes. The copy holds every value type it needs, so the package uses nothing else in
  the repo. It also refuses an empty name, `""`, for a link: only a name or `~` is allowed.

No command uses `internal/decision` yet. `just write` keeps reading decisions as it does today.

Not included: comparing entries or files, such as a name decided twice or a link to a name nobody
decided. That is the next change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/decision` is new. No existing code changes.
- Lint: `.golangci.yml` gets rules for `internal/decision`.
- Dependencies: none new.
