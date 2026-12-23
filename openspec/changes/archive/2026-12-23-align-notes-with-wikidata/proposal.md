# Proposal

## Why

The note schemas now record, with `x-gap`, every way the vault falls short of
Wikidata's model, and the vault follows Wikidata's model. This change settles
part of what the wikidata-note-schemas change left pending.

## What Changes

Each fix changes the schemas, the notes, the writer and whatever reads the notes.

2. **Qualifiers and references nested: won't fix.** `certainty` and `chronology` move under the
   statement they qualify, and `sources` under each statement as its reference. The
   schemas, the loader and the writer learn nesting.
11. **Shinar.** Its `certainty` doubts whether Shinar is a place of its own, not a fact
    about it, so it is stated as Wikidata states such a doubt.
12. **`decisions.yaml` and `borders.yaml` as JSON Schema.** Both move from the repo's
    own format to JSON Schema in YAML, like the note schemas.

## Open Questions

Each is the first task of its fix, decided with the user before it is built:

- 2: the nested form in a note's YAML, and which statement Abraham's `chronology`
  qualifies when it covers several dates.
- 11: `said to be the same as` (P460) Babylon, sourced to TIPNR, in place of
  `certainty`; or another form.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change skips specs.

## Impact

- Vault: the notes of Shinar and Babylon change, through `just write`.
- Code: `internal/model` (schemas), `internal/vault` (loader, check), `internal/write` (writer,
  decisions), `internal/borders` and `internal/site` (reader of the changed property).
- Agent: `agent/conventions.md` and the decisions files, for the new properties and
  forms.
