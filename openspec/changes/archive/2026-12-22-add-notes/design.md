# Design

## Context

See proposal.md for why. `internal/model` has a struct per note type and loads a note's
properties, checked against its schema. `internal/vault` reads the vault for every command
and holds today's rules, in `check.go`.

The code that uses the new package looks like this:

```go
all, err := notes.Load(os.DirFS("vault"))

abraham := all.People["abraham"]
terah, ok := all.Person(abraham.Father) // false if there is no note yet

err = all.Check()
```

## Goals / Non-Goals

**Goals:**

- `internal/model` knows one note and `internal/notes` all of them. `internal/notes` uses
  `internal/model`, which uses nothing else in the repo.

**Non-Goals:**

- Moving a command to `internal/notes`, or removing anything from `internal/vault`.
- Links that no note stores, such as a father's children. `internal/graph` derives them.

## Decisions

**Notes are held by name.** A link is a file name, so `Notes` has a map per note type, such
as `People map[string]model.Person`. The structs keep their links as text, and
`all.Person(link)` looks the note up. A link may have no note yet, so it also returns
whether there is one.

**A chapter has its text in a field.** `Chapter.Text` is tagged `yaml:"-"` and
`validate:"-"`, so loading the properties skips it and works alike for all seven types.
`Load` then fills it from the Markdown and calls `Text.Validate`.

**`internal/notes` copies the text, and `internal/model` judges it.** The structs can hold a
mistake for `Validate` to find: a verse without a number has 0, a verse keeps its own ID,
and a cross-reference without a score differs from one with a score of 0.

**A rule goes where its mistake can be seen.**

| Rule on           | Where                        | When    |
| ----------------- | ---------------------------- | ------- |
| properties        | `internal/model`, done       | `Load`  |
| a chapter's text  | `internal/model`, `Validate` | `Load`  |
| a file            | `internal/notes`             | `Load`  |
| two or more notes | `internal/notes`             | `Check` |

**`Load` and `Check` stop at the first mistake.** Every rule returns an error, so they all
work alike. Both go through the notes in order, so the same mistake always comes up first.
Listing every problem would show more at once, but needs a second way to report a rule.

**Names are unique in `Load`, not `Check`.** Notes are held by name, so a second note with
the same name would replace the first before `Check` ran.

**The build comes first, then each rule on its own.** Each rule is one task with its own
test, so it can be looked at, changed or dropped alone.

## Risks / Trade-offs

- [The rules exist twice until the commands move] -> `internal/vault` stays as it is, and
  is removed when they do.
- [The text of two notes is removed] -> it stays in git's history.
