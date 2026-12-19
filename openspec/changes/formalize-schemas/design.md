# Design

## Context

See proposal.md for why. Today:

- `internal/vault/check.go` holds the property table as Go: `properties` (the note types
  that may store each property, whether it is required, and a `valueKind`),
  `valueForms` (each kind's message, such as `a link, such as "[[terah]]"`),
  `dateProperties`, and `inverses` (derived names that must not be stored, such as
  `children`). `agent/schemas/notes.md` is the same table as Markdown, with the Wikidata
  property and a prose inverse that the Go copy lacks.
- `internal/write/decisions.go` reads a decisions file into Go structs with unknown
  fields refused, then `checkEntities` checks its shape: `openbible` and `site` for
  places only, `tipnr` not for events and periods, `certainty` as `probable` or
  `possible`, `wikidata` as an item ID, a theographic or tipnr ID present, `site` only
  with `openbible`. `skipped` reads `everywhere` or verse numbers. The same function
  also checks what spans entities: one note name per entity, one entity per ID.
  `agent/schemas/decisions.yaml` is a commented sketch of the same.
- `openbook` reads its folders from fixed paths in `cmd/openbook/main.go`, such as
  `agent/decisions` and `vault`, which tests replace.

## Goals / Non-Goals

**Goals:**

- One file per form, read by the agent and by the command that enforces it.
- The conventions keep only judgement: a rule about a field's form lives in its
  schema.
- `just check` and `just write` report the same problems, in the same words.
- A form named in a schema, such as `link`, is checked by one piece of code.

**Non-Goals:**

- Checks that need the sources or other files: they stay in code.
- The order `just write` writes properties in, which stays in `internal/write`.
- `agent/schemas/report.md`, a template no code reads.

## Decisions

**A small YAML vocabulary, not JSON Schema.** Each schema is plain YAML that Go reads
into structs: names, lists and a few fixed keys. The value forms are named in the file
and checked in Go, one function per form. Alternative: JSON Schema, rejected because it
needs a new dependency, changes every problem message, has no natural place for a
property's Wikidata ID or derived inverse, and composes a property allowed in several
note types only through `$ref` and `if`/`then`, which the agent reads less easily than a
list.

**`notes.yaml`.** A comment at the top says how properties are named. Then:

```yaml
forms:                       # each value form, as problems describe it
  link: 'a link, such as "[[terah]]"'
  year: a year, such as -2166
properties:
  father:
    stored_in: [person]
    value: link
    wikidata: P22
    derived: [child, children]   # never stored
    description: ...             # only where the form does not say it all
  aliases:
    stored_in: [chapter, person, place, group, event, period]
    required: true
    value: texts
```

`check.go` loads it into the `properties` map it has now, builds `inverses` from the
`derived` lists and `dateProperties` from the `year` form, and fails if a property names
a form it does not know. `instance_of` and `chronology` keep their own checks, as
`value: any`.

**`decisions.yaml`.** The same vocabulary:

```yaml
sections: [people, places, groups, events, periods, verses, skip]
fields:
  theographic:
    in: [people, places, groups, events, periods]
    value: record_ids            # one ID or a list, each starting with rec
    description: the main record first, if there are several
  tipnr:
    in: [people, places, groups]
    value: tipnr_id              # Name@Reference, or a tribe's name
  openbible:
    in: [places]
    value: text
  certainty:
    in: [people, places, groups, events, periods]
    value: [probable, possible]  # a list is the values allowed
    description: left out when certain
  choose:
    description: '[] leaves the property out'
needs_one_of: [theographic, tipnr]
```

`decisions.go` keeps reading into its structs, then checks each entity against the
schema in place of the shape checks in `checkEntities`. `choose` keys are checked
against `notes.yaml`: a choice must be a property its note type may store. The checks
that span entities and the sources stay.

**The conventions point to the schema.** "The decisions file" in
`agent/conventions.md` loses each field's form, which the schema's forms and
descriptions now give, and keeps the judgements: when `choose` is used, what counts as
a period, which entities to name though the chapter does not, and when to `skip`. The
two forms that are new, `record_ids` and `tipnr_id`, are met by every decisions file
today, so no decision changes.

**Next to the code that enforces it.** `notes.yaml` lives in `internal/vault/` and
`decisions.yaml` in `internal/write/`, each built into `openbook` with `go:embed`, which
reads only files in its package's folder. No command finds a schema at run time, and
tests use the same embedded file as the command. `write` reads the notes schema through
`internal/vault`, which it already imports, to check `choose` keys. Alternative: keep
them in `agent/schemas/`, beside what else the agent reads, rejected because a schema is
first the code's: it would need a folder found at run time, and tests reaching out of
their package. The agent reads them where they are: `agent/conventions.md` links to
them, as it does to every file the agent reads, and `agent/schemas/` keeps only
`report.md`.

**Messages stay.** Each problem keeps its words: the form's text comes from the file,
such as `"father" must be a link, such as "[[terah]]"`, and the rest from the code as
now.

## Risks / Trade-offs

- [A schema file is edited into a form the code cannot read] → Loading fails with the
  file, key and reason, before any note or decision is checked.
- [The vocabulary grows a key for every new rule] → Only shape goes in the files. A
  rule that needs another file or a source stays in code, as the proposal says.
- [`notes.md`'s prose is lost] → Each property's meaning moves to its `description`,
  and the naming rule to the top comment; nothing is dropped.

## Migration Plan

1. Write `notes.yaml` from `notes.md` and the Go table, and load it in `check.go`; run
   `just check` and compare with before.
2. Rewrite `decisions.yaml` and check decisions against it; run `just write genesis-11`
   and compare.
3. Delete `notes.md` and the Go tables, and update references.

Rollback: revert the commits; no note or decision changes.
