# Tasks

Each "Decide" task is settled with the user and recorded under "Decided" in design.md
before the tasks after it start. Each fix's last task verifies with `just lint`,
`just test` and `just check`, and that its `x-gap` is gone.

## 1. Nesting, with Shinar

- Won't fix: 1.1 Decide the nested form of a qualifier and a reference in a note's YAML, which statement each `certainty` and `chronology` qualifies, including Abraham's dates, and how Shinar's doubt is stated; verify that design.md records it
- Won't fix: 1.2 Teach the schemas, the loader and `just check` nested qualifiers and references; verify with `schemas_test.go` and `check_test.go` cases for a nested `certainty`, `chronology` and `sources`
- Won't fix: 1.3 Have the writer nest `certainty`, `chronology` and `sources` as decided, state Shinar's doubt as decided, and run `just write` for each imported chapter; verify with `write_test.go` and the vault's diff
- Won't fix: 1.4 Update the readers of the moved properties in `internal/site`, `internal/graph` and `internal/brief`, and `agent/conventions.md`; remove the scope `x-gap`s of `certainty`, `chronology` and `sources`; verify as above and that the site shows certainty and sources as before
- [x] 1.5 Decide how Shinar's doubt is stated as a flat property, record it in design.md, and build it: schema, writer, `just write`, readers; verify with `just lint`, `just test` and `just check`

## 2. Items for words

- [ ] 2.1 Decide the item for each note type, for "probable" and "possible", for "traditional" and for each source, looked up on Wikidata, and how a source without an item is stated; verify that design.md records it
- [ ] 2.2 Change the value types of `instance_of`, `certainty`, `chronology` and `sources` to items, have the writer write them, run `just write`, update the readers, and remove their datatype `x-gap`s; verify as above

## 3. Several values

- [ ] 3.1 Decide whether `instance_of`, `part_of`, `located_in`, `time_period` and `follows` always hold a list or a list only when there are several; verify that design.md records it
- [ ] 3.2 Change their value types, the writer, the notes and the readers, and remove their `x-gap`s; verify as above

## 4. Inverses stored

- [ ] 4.1 Decide the property names for `child`, `has_part`, `contains`, `followed_by` and `participant_in`, and where each is stored; verify that design.md records it
- [ ] 4.2 Add the properties to the schemas in place of `x-derived`, have the writer store both sides, check both sides as `spouse` is checked, rewrite the notes, have the readers read the stored side, and remove the `x-gap`s; verify as above

## 5. `participant` off periods

- [ ] 5.1 Decide the property Wikidata allows for a period's people; verify that design.md records it
- [ ] 5.2 Add it to the period schema in place of `participant`, change the writer, the notes and the readers, and remove the `x-gap`; verify as above

## 6. `ethnic_group`

- [ ] 6.1 Decide which groups are tribes and nations, and how the writer tells them from other groups; verify that design.md records it
- [ ] 6.2 Add `ethnic_group` (P172) to the person schema, have the writer put tribes and nations there, rewrite the notes, update the readers, and remove `member_of`'s `x-gap`; verify as above

## 7. `verses`

- [ ] 7.1 Decide whether `verses` holds text, such as "Genesis 11:31", or moves to a property that takes links, and how the site keeps linking verses; verify that design.md records it
- [ ] 7.2 Change the value type, the writer, the notes and the readers, and remove the `x-gap`; verify as above

## 8. Dates as Wikidata times

- [ ] 8.1 Decide how a date states its precision and calendar in YAML, and the calendar of a year before the common era; verify that design.md records it
- [ ] 8.2 Change the `time` value type, the writer, the notes and the readers, including `checkChronology`, and remove the `x-gap`; verify as above

## 9. No value

- [ ] 9.1 Decide how a place with no site states Wikidata's no value in YAML; verify that design.md records it
- [ ] 9.2 Change the `globe-coordinate` value type, the writer, the notes and the readers, and remove the `x-gap`; verify as above

## 10. Links as items

- [ ] 10.1 Decide how a link states its note's Wikidata item, and how a link to a note without an item is stated; verify that design.md records it
- [ ] 10.2 Change the `item` and `items` value types, the writer, the notes and the readers, and remove the `x-gap`s; verify as above

## 11. `decisions.yaml` and `borders.yaml` as JSON Schema

- [ ] 11.1 Replace `internal/write/decisions.yaml` with a JSON Schema in YAML, and have `just write` validate each decisions file against it with the same library; verify with `internal/write` tests and that every file in `agent/decisions` passes
- [ ] 11.2 Replace `internal/borders/borders.yaml` the same way for `just borders`; verify with `internal/borders` tests and that every file in `agent/borders` passes

## 12. No gap left

- [ ] 12.1 Have the alignment test fail any `x-gap` but the won't-fix scope gaps of `certainty`, `chronology` and `sources`; verify with `just lint`, `just test`, `just check` and that `grep -r x-gap internal/vault` finds only those

## 13. Our own properties

- [ ] 13.1 Decide, for each of `aliases`, `place_type`, `coordinate_confidence`, `verse_count`, `border_of`, `border_places`, `style`, `wikidata`, `theographic_id` and `tipnr_id`, the Wikidata property or form it maps to, looked up on Wikidata, or that it stays our own; verify that design.md records it
- [ ] 13.2 Map each as decided: schema, writer, `just write`, readers and the alignment test's list of our own properties; verify with `just lint`, `just test` and `just check`

## 14. Link targets

- [ ] 14.1 Have `just check` report a link whose note is not of a type Wikidata's value-type constraint allows for its property, such as `father` linking a place, with each property's allowed note types in its schema; verify with `check_test.go` cases and that the vault passes
