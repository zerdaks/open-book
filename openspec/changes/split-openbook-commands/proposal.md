# Proposal

## Why

`cmd/openbook` is a single program with five subcommands, `fetch`, `import`, `write`,
`check` and `site`, sharing one 500-line `main.go`, one environment struct and one test
file. That is the shape of a tool you install, like `code-tree`. Open Book's commands
are scripts that `just` runs, like `piggy-bank`'s: each does one job. Each new job adds
another case to a dispatcher and more fields to a struct every other subcommand shares.

## What Changes

- Each subcommand becomes its own small program: `cmd/fetch`, `cmd/import`,
  `cmd/write`, `cmd/check` and `cmd/site`, each with its own `main.go`, its own tests and
  only the folders it uses.
- `just fetch`, `just import <chapter>`, `just write <chapter>`, `just check` and `just
  site` keep their names, arguments, output and exit codes. Only the program each one
  runs changes.
- Loading the sources with their inconsistencies, which `import` and `write` both do,
  moves into `internal/sources`. Saving notes into the vault moves into
  `internal/write`, beside the notes it saves.
- `cmd/openbook/inconsistencies.yaml` moves to `internal/sources/`, beside the code that
  reads it, and is built in there.
- `cmd/openbook` is removed. Messages, comments and documents that name `openbook
  <subcommand>` name the `just` recipe instead, such as "run just fetch".

No vault note, brief or site page changes, except the brief's first line, which names
`just import` in place of `openbook import`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change skips specs: it is a refactor, and what each recipe does is unchanged.

## Impact

- Code: `cmd/openbook/` is replaced by five folders in `cmd/`; `internal/sources` gains
  the inconsistencies file and a loader that applies it; `internal/write` gains `Save`.
- `justfile`: five recipes run new programs.
- Documents: `README.md`, `agent/conventions.md`, comments in `notes.yaml`,
  `decisions.yaml`, `.gitignore`, `site/.prettierignore` and two site files.
- `docs/improve.md` is a log of past work and keeps its old command names.
