# Design

## Context

See proposal.md for why. Today `cmd/openbook/main.go` holds:

- `run`, which dispatches on the first argument, and `env`, one struct of every
  subcommand's writers, folders, HTTP client, clock and inconsistencies reader, so that
  tests can replace them;
- one function per subcommand: `fetch`, `importChapter`, `writeChapter`, `check` and
  `writeSite`;
- helpers that some subcommands share: `gather` (`import`, `write`), `count` and `printf`
  (all), `updateNotes` (`write`), `writeIn` (`import`), `writePages` and
  `removeMarkdown` (`site`);
- `inconsistencies.yaml`, embedded with `//go:embed` and read by `gather`.

`main_test.go` tests every subcommand through `run`.

## Goals / Non-Goals

**Goals:**

- Each command is one `main.go` that reads top to bottom: check the arguments, do the
  job, print, exit.
- Each command's tests replace only what that command uses.
- Shared logic lives in `internal/`, never in another command.

**Non-Goals:**

- New behaviour, flags or output for any command.
- A shared command framework, such as a package of flag or output helpers.
- Renaming the `just` recipes.

## Decisions

**One folder per recipe.** `cmd/fetch`, `cmd/import`, `cmd/write`, `cmd/check` and
`cmd/site`, named after the recipes that run them. `import` is a
Go keyword, but only as an identifier: a folder and program may be named `import`,
since a command's package is `main`. Alternative: `cmd/openbook-fetch` and so on,
rejected as noise that `just` already hides.

**Each command's own `run`.** `main` calls
`run(args, stdout, stderr, <what it uses>) int` and exits with its result. What it uses is a few plain arguments or a small struct of its own:
folders for `import`, `write`, `check` and `site`, and the HTTP client, clock and file
list for `fetch`. Tests call `run` with temporary folders. Alternative: keep one shared
`env`, rejected because each command would carry fields it never reads.

**Exit codes stay per command.** Each `main.go` declares the 0, 1 and 2 it uses, with a
comment saying they match the other commands. Three constants are not worth a shared
package.

**`count` and `printf` are copied, not shared.** Each is a few lines. Copying them into
the commands that use them keeps each `main.go` self-contained. Alternative: an
`internal/cli` package, rejected as the framework the non-goals exclude. If a third
helper appears in every command, that decision is worth revisiting.

**Loading the sources moves to `internal/sources`.** `inconsistencies.yaml` moves to
`internal/sources/`, embedded there, beside `inconsistencies.go`, which reads it. It
cannot stay in a command's folder, since `//go:embed` reaches only its own package's
folder and both `import` and `write` need it. A new `sources.LoadChecked(fsys)` reads
the embedded file, loads the library and names the file in its errors, as `gather`
does now. `import` and `write` call it, then
`brief.Gather`. Their `run` still takes an inconsistencies reader, so that tests can use
the excerpts in `internal/sources/testdata`, and `main` passes the embedded one.
Alternative: a `gather` in `internal/brief`, rejected because `write` needs the library
as well as the brief, and the library belongs to `sources`.

**Saving notes is `write.Save`.** `updateNotes` moves to `internal/write/save.go` as
`Save(dir string, files []File) (int, error)`, beside the `File`s it saves, with
`Remove(dir string, paths []string) error` for notes to delete. It works on the vault
through `os.OpenRoot`, as now, so it cannot touch a file outside it. Any command that
writes notes calls it rather than keeping its own copy. Alternative: keep it in
`cmd/write`, rejected because writing notes is `internal/write`'s job and a second
command that writes notes would copy it.

**Other helpers move with their one command.** `writeIn` goes to `cmd/import`, and
`writePages` and `removeMarkdown` to `cmd/site`.

**Tests split with their commands.** Each test in `cmd/openbook/main_test.go` moves to
the command it covers, and calls that command's `run`. `TestRun_Usage` becomes one
usage case per command. `TestInconsistenciesFile`, which checks the real file, moves to
`internal/sources`.

**Names in text follow the recipes.** Messages a user sees name the recipe, such as
"run just fetch" and "list it in internal/sources/inconsistencies.yaml". Documents that
say `openbook write` say `just write`. `agent/conventions.md` points to each command's
own documentation in its `main.go`.

## Risks / Trade-offs

- [`go run ./cmd/<job>` compiles each command apart, so the first run of each is slower]
  → Go's build cache shares the packages, so only the small `main` is rebuilt.
- [Helpers copied into several commands can drift apart] → They are a few lines, and
  each command's tests check its output.

## Migration Plan

Nothing in the vault changes. The `just` recipes keep their names, so the
`/add-chapter` skill and `agent/conventions.md`'s steps work unchanged. Rollback is
reverting the change.
