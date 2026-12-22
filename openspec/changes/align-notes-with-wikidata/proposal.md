# Proposal

## Why

The note schemas now record, with `x-gap`, every way the vault falls short of
Wikidata's model, and the vault follows Wikidata's model. This change closes every gap,
so the schemas carry no `x-gap`, and settles what the wikidata-note-schemas change left
pending.

## What Changes

Each fix changes the schemas, the notes, the writer and whatever reads the notes, and
removes its `x-gap`.

1. **Items for words.** `instance_of` (P31), `certainty` (P1480), `chronology` (P459)
   and `sources` (P248) hold Wikidata items in place of words and names.
2. **Qualifiers and references nested: won't fix.** `certainty` and `chronology` move under the
   statement they qualify, and `sources` under each statement as its reference. The
   schemas, the loader and the writer learn nesting.
3. **`verses` as text.** P958 takes text, so `verses` holds text, or moves to a
   property that takes links.
4. **Tribes and nations under P172.** `member_of` keeps groups; tribes and nations move
   to a new `ethnic_group` (P172).
5. **Links as items.** A link stands for its note's Wikidata item, where Wikidata links
   items.
6. **Dates as Wikidata times.** A date carries its precision and calendar.
7. **`participant` off periods.** A period's people move to a property Wikidata allows
   on a period.
8. **Inverses stored.** `child` (P40), `has_part` (P527), `contains` (P150),
   `followed_by` (P156) and `participant_in` (P1344) are stored on both sides, as
   `spouse` and `sibling` are, in place of derived.
9. **Several values.** `instance_of`, `part_of`, `located_in`, `time_period` and
   `follows` take a list.
10. **No value.** A place with no site states Wikidata's no value in place of `[]`.
11. **Shinar.** Its `certainty` doubts whether Shinar is a place of its own, not a fact
    about it, so it is stated as Wikidata states such a doubt.
12. **`decisions.yaml` and `borders.yaml` as JSON Schema.** Both move from the repo's
    own format to JSON Schema in YAML, like the note schemas.
13. **Our own properties.** `aliases`, `place_type`, `coordinate_confidence`,
    `verse_count`, `border_of`, `border_places`, `style`, `wikidata`, `theographic_id`
    and `tipnr_id` each map to Wikidata, or stay our own by decision.
14. **Link targets checked.** A link points to a note of a type Wikidata allows for its
    property, such as `father` to a person.

## Open Questions

Each is the first task of its fix, decided with the user before it is built:

- 1: the items for each note type, for "probable" and "possible", for "traditional",
  and for each source; Theographic and TIPNR may have no item.
- 2: the nested form in a note's YAML, and which statement Abraham's `chronology`
  qualifies when it covers several dates.
- 3: text such as "Genesis 11:31", or another property.
- 5: how a link to a note without a Wikidata item is stated.
- 6: the calendar of a year before the common era.
- 7: the property for a period's people.
- 10: how no value is written in YAML.
- 11: `said to be the same as` (P460) Babylon, sourced to TIPNR, in place of
  `certainty`; or another form.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change skips specs.

## Impact

- Vault: every note changes, through `just write` once the writer follows the schemas.
- Code: `internal/model` (schemas), `internal/vault` (loader, check), `internal/write` (writer,
  decisions), `internal/borders`, `internal/site` and `internal/graph` (readers of the
  changed properties), and `internal/brief`.
- Agent: `agent/conventions.md` and the decisions files, for the new properties and
  forms.
- Tests: the alignment test ends with no gap to allow.
