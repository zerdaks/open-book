# Design

## Context

See proposal.md for why. `internal/vault/schemas.go` embeds the schema files, and
`schema.go` beside it reads them into tables for `just check` and the writer. Go can only
embed files from a package's own folder, so the package that holds the schemas must be
the one that embeds them.

## Goals / Non-Goals

**Goals:**

- `internal/model` is written from scratch and imports nothing from the repo.

**Non-Goals:**

- Checking the note structs against the schemas. A note with a property its struct lacks
  fails to load.
- Having `just check`, the site, the graph or the writer read the structs.
- Moving or rewriting `internal/vault`'s own schema code.
- Structs for decisions and borders files.

## Decisions

**`internal/model` exports the embedded files.** `internal/vault` replaces its own embed
with `model.SchemaFiles` and keeps the rest of its code. Copying the files instead would
leave two versions to edit.

**One struct per schema file, with named fields.** `PersonSchema` has a field for each
property of a person, and `CommonSchema` one for each value type, so a wrong name is
refused when the file loads, as is a keyword no struct knows. Names in
`dependentRequired` and `dependentSchemas` are fields too. One generic struct with maps
would list each property once less in Go, but accept any name.

**A schema file must be complete and compile.** YAML loads a missing key as an empty
field, so the fields every file must fill are tagged `validate:"required"` for
`go-playground/validator`. Compiling with `jsonschema` then refuses a wrong value, such
as `minItems: 3.5`, and a `$ref` to nothing. Tags also list the names that `required` and
`dependentRequired` may hold, and the form of a Wikidata ID and datatype, which JSON
Schema leaves open.

`x-derived` stays a map: `child: ~` names an inverse that no page shows, and a named
field would load it the same as a missing one.

**One flat struct per note type.** Its fields follow the schema's order and are named by
`yaml` tags. Shared properties are repeated in each struct, as they are in the schemas,
so each struct reads on its own.

**Plain types, with the zero value for an absent property.** Links and text are
`string`, lists `[]string`, years and counts `int`, coordinates `[]float64`. The schemas
refuse a year or a count of 0 and empty text, so zero is never a real value there. A
`coordinate_confidence` can be 0, but it is present exactly when coordinates are.
`coordinate_location: []` loads as an empty list, not nil, so "no site" stays distinct
from "not given". Pointers would say the same with more code.

**A note is validated, then decoded.** Strict YAML decoding alone is not strict enough:
it refuses an unknown property, but turns `2.5` into `2` and `3` into `"3"` without an
error. So the note loader validates the front matter against the note type's compiled
schema first, then decodes it with unknown fields refused. Empty front matter is
validated as a note with no properties.

**The package has its own test notes.** The example notes in `internal/vault/testdata`
read like real notes and leave many properties empty, and have no border. New notes in
`internal/model/testdata` fill every property. An event and a period need two each,
since a `point_in_time` excludes a `start_time`.

## Risks / Trade-offs

- [The structs have no user yet] -> the tests keep them right until a later change has the commands read them.
- [`align-notes-with-wikidata` changes the schemas] -> each of its fixes also changes
  the structs.
