# Design

## Context

See proposal.md for why. Today `internal/vault/schema.go` embeds `notes.yaml` and loads
it into tables: each property's note types, whether it is required, its value form, and
the derived names. `check.go` uses them in `checkProperties` (unknown, misplaced,
derived and missing properties, and `instance_of` against the folder) and `checkValues`
(each value's form, worded from `forms`). `vault.Stores` and `vault.IsDate` answer the
writer from the same tables. Every other check in `check.go` looks at the note's body
or at other notes, and stays as it is.

A note's front matter is parsed by `go.yaml.in/yaml/v3` into `map[string]any`. No note
holds an empty value; `coordinate_location: []` is allowed and records that a place has
no site.

## Goals / Non-Goals

**Goals:**

- The schemas take over exactly what `notes.yaml` did, and the vault passes unchanged.
- Each schema reads on its own: a reader of `person.schema.yaml` sees every property a
  person note can have.

**Non-Goals:**

- Nesting qualifiers, or items in place of words: the follow-ups.
- Moving checks between notes, or of a note's body, into the schemas.
- `decisions.yaml` and `borders.yaml`.

## Decisions

**Draft 2020-12, with `santhosh-tekuri/jsonschema/v6`.** It is pure Go, supports
2020-12 and `$ref` across files, and ignores unknown keywords, so `x-wikidata` and
`x-derived` need no vocabulary. `xeipuuv/gojsonschema` stops at draft 7 and is no
longer maintained; `google/jsonschema-go` is younger and less complete.

**Schemas are YAML, embedded, and compiled once.** `internal/vault` embeds
`*.schema.yaml`, decodes each with yaml/v3, and adds it to the compiler under its file
name, so `$ref: common.schema.yaml#/$defs/item` resolves without a network. A note's
schema is chosen by its folder, through the existing `noteTypes` table. Compiling at
package load, as `mustLoadSchema` does today, keeps a broken schema a test failure
rather than a run-time one.

**`common.schema.yaml` holds every value type, named after Wikidata's datatypes where
they match.** `item` (a link such as `"[[terah]]"`), `items`, `time` (a whole year),
`globe-coordinate` (a latitude and a longitude in range, or `[]`), `string` (not
empty), `strings` and `item-id` (`Q` and digits), and the project's own `count`,
`confidence` and `certainty`. Each has a `description` worded as the form a wrong value
must take. A list type sets `minItems: 1`, so an empty value fails as it does today for
required properties; no note has one.

**One property, one block, repeated per type.** A property stored in several types,
such as `sources`, is written in each type's schema rather than shared through `$ref`
to a property def. A shared def would hide a type's properties behind references,
and the repetition is a few lines. A test asserts that a property has the same
definition, `x-wikidata` and `x-derived` in every schema that has it, so the copies
cannot drift.

**A test shows the gaps from Wikidata.** Each value type gives its Wikidata datatype
as `x-datatype`, and the test holds what Wikidata says of each `x-wikidata` ID: its
datatype, and whether an item's statement may use it or only a qualifier or reference.
A property that differs is a gap, and must say so with `x-gap`, which records every
gap: on a property, such as `instance_of` holding a word, and on a value type, such as
`item` linking a note where Wikidata links an item. The test fails a gap it finds
without `x-gap`; gaps it cannot find, such as `member_of` holding tribes, are recorded
the same way. It also lists the project's own properties, those without `x-wikidata`,
so a new one fails too.

**`instance_of` is fixed with `const`** to the type's word, replacing the Go check
against the folder. The chapter schema has no `instance_of`, as today.

**`x-wikidata` is one property ID.** Since `located_in` maps to P131 alone, no property
needs two. A test checks each ID's form, `P` and digits, as `schemaProperty.check` does
today, and that no derived name is also a property.

**What `vault` reads from the schemas.** One loader walks each compiled type's
`properties`: `Stores` is "the type's schema has it", `IsDate` is "its `$ref` is
`time`", and the derived names come from `x-derived`, kept in file order so a message
still reads "father and mother".

**Problems keep today's wording, one per failing property.** `checkProperties` and
`checkValues` become one `checkSchema`. Unknown, misplaced, derived and missing
properties and a wrong `instance_of` are worded from the schemas' tables, as today. The
library then validates the front matter, and each property it refuses is reported once
as `"<property>" must be <its value type's description>`, such as `"father" must be a
link, such as "[[terah]]"`; a property without a shared value type would get
`"<property>": <the library's message>`. `checkChronology` stays in Go: it ties the
dates to `chronology`, and the first follow-up replaces it by nesting.

**yaml/v3 values go to the validator as they are.** `int`, `float64`, `string`,
`[]any` and `map[string]any` are what the library accepts. A test with a year and
coordinates confirms it; if it does not, the front matter is passed through
`encoding/json` first.

## Risks / Trade-offs

- [A schema mistake passes notes it should not] -> `check_test.go` keeps its cases
  for every form and placement, run against the schemas, and the real vault must pass.
- [A new dependency] -> one library, no transitive network or cgo.
