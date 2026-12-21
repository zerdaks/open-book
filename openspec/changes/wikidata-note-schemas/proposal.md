# Proposal

## Why

The vault takes Wikidata as its data model, but nothing checks that it follows it.
`internal/vault/notes.yaml` is the repo's own format: it pairs each property with a
Wikidata ID and checks only a value's form, such as "a link". So `instance_of: place`
passes though Wikidata expects an item, qualifiers such as `certainty` sit at the top of
a note though Wikidata puts them under one statement, and a field can be added without
saying how it maps. This check comes first, so the fixes that follow have something to
pass.

## What Changes

1. **One JSON Schema per note type, written in YAML.** `notes.yaml` is replaced in
   `internal/vault` by `chapter.schema.yaml`, `person.schema.yaml`, `place.schema.yaml`,
   `group.schema.yaml`, `event.schema.yaml`, `period.schema.yaml` and
   `border.schema.yaml`, with the shared
   value types (item link, item ID, year, coordinates, text) in `common.schema.yaml`.
2. **Each property says what it is in Wikidata.** It gives its Wikidata datatype through
   a shared type and its Wikidata ID as an `x-wikidata` annotation. A property without
   `x-wikidata` is the project's own, such as `verse_count`; there is no other marker.
   A derived inverse, such as `contains`, is an `x-derived` annotation.
3. **Nothing extra.** Each schema sets `additionalProperties: false`, so any field not
   in it fails.
4. **`just check` uses the schemas.** It validates every note against its type's
   schema with a Go JSON Schema library. `internal/vault` reads the annotations, and
   `vault.Stores` and `vault.IsDate` answer from them.

The schemas describe the notes as they are today, so `just check` passes and no note
changes. They are the substrate: later changes tighten them one at a time, each fixing
the notes and the writer with it:

1. words or names where Wikidata takes items: `instance_of`, `certainty`,
   `chronology` and `sources`;
2. on the note where Wikidata makes them qualifiers or a reference: `certainty`,
   `chronology` and `sources`, nested under the statements they qualify; that change
   adds nesting to the schemas, the loader and the writer, and comes first;
3. links where Wikidata takes text: `verses` (P958);
4. tribes and nations in `member_of` (P463), where Wikidata's practice is P172 ethnic
   group;
5. links to notes, where Wikidata links items: every linking property;
6. bare years, where Wikidata's times carry a precision and a calendar: every date;
7. `participant` (P710) on periods, where Wikidata allows it on occurrences only;
8. inverses derived, where Wikidata states them: P40 child for `father` and `mother`,
   P527 for `part_of`, P150 for `located_in`, P156 for `follows` and P1344 for
   `participant`;
9. one value where Wikidata allows several: `instance_of`, `part_of`, `located_in`,
   `time_period` and `follows`;
10. `[]` for a place with no site, where Wikidata states no value.

Each is recorded in the schemas with `x-gap`. Also pending:

- Shinar's `certainty`, which also needs a decision on which fact it belongs to, since
  its doubt is about whether Shinar is its own place, not its location.

Later, `decisions.yaml` and `borders.yaml`, in the same custom format, can follow.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change skips specs.

## Impact

- Code: `internal/vault` (schemas, loader, check). `internal/write` keeps calling
  `vault.Stores` and `vault.IsDate`.
- Removed: `internal/vault/notes.yaml` and its loader.
- References to `notes.yaml` point to the schemas: `agent/conventions.md`, which tells
  the agent where a note's properties are listed; the comments in
  `internal/write/annotation.go` and `internal/brief/render.go`; a description in
  `internal/write/decisions.yaml`; and the lint exceptions in `.golangci.yml`.
- New dependency: a Go JSON Schema library, such as `santhosh-tekuri/jsonschema`.
- Messages: `just check` keeps today's wording, taken from the schemas' descriptions.
- Vault: no note changes; `just check` passes.
