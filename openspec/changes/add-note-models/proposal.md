# Proposal

## Why

The note schemas say what each note type holds, but no Go type does: the code reads
notes as untyped maps, and a mistyped schema key, such as `x-dervied`, is ignored. This
change adds a Go struct for each note type and one for each schema file.

## What Changes

- The eight `*.schema.yaml` files move from `internal/vault` to a new package,
  `internal/model`. `internal/vault` reads them from there.
- `internal/model` gets one struct per note type (`Chapter`, `Person`, `Place`,
  `Group`, `Event`, `Period`, `Border`) and one per schema file, such as
  `PersonSchema`.
- It loads both strictly: an unknown or missing schema key is an error, and a note must
  pass its schema before it fills its struct.

No command loads the schemas or notes into the structs yet; only the tests do. No note
changes. `just check` also refuses unknown place types, repeated links and text,
`verses` that link to no verse, and a border without `verses`.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/model` is new. In `internal/vault`, only where the schema files are
  read from changes.
- Lint: `.golangci.yml` gets rules for `internal/model`.
- Docs: `agent/conventions.md`, a comment in `internal/write/decisions.schema.yaml`, and
  the open changes `align-notes-with-wikidata` and `add-map-layer` give the schemas'
  new location.
- Dependencies: `go-playground/validator`, which refuses a schema file that lacks a key.
