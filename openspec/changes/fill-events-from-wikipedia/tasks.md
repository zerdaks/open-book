# Tasks

## 1. Decisions

- [x] 1.1 In `internal/write/decisions.yaml`, add `wikipedia` (events only; the article's title) and `passage` (events only; one or more OSIS ranges such as `Gen.15.7-21` or `Exod.24.1-Exod.24.11`), make `wikipedia` need `passage` and `wikidata`, and set `needs_one_of: [theographic, tipnr, wikipedia]`; let the schema's `needs` take a list; verify `just test` passes with schema tests for a list `needs`, a `wikipedia` on a person (refused) and an event with `wikipedia` but no `passage` (refused)
- [x] 1.2 In `decisions.go` (and `records.go`, which has the BSB), read `wikipedia` and `passage` into the entity and parse each range; refuse a range that does not parse, spans two books, runs backwards or names a verse the Berean Standard Bible lacks, and an event with both `wikipedia` and `theographic`; verify with tests for each refusal and for a valid one-chapter and multi-chapter passage

## 2. Writing the note

- [ ] 2.1 In `write.go`, make `entitiesToWrite` add every decided event whose passage touches the chapter being written; verify with a test that an event over Exodus 19–24 is written by a write of Exodus 20 and comes out identical from a write of Exodus 24
- [ ] 2.2 In `annotation.go`, write such an event's `verses` from its passage and nothing from Theographic; add a Wikipedia source constant in `records.go` and list it in `sources` when the entity has `wikipedia`; verify with a test whose expected note has `instance_of`, `verses`, `sources: [Wikipedia, Wikidata]` and `wikidata`, and no date or `chronology`
- [ ] 2.3 Check that an undated event from a passage reaches the site: its verses' margin notes link it and the events list places it by first verse; verify with a site test or `just run` on a fixture vault

## 3. Rules and report

- [ ] 3.1 In `agent/conventions.md`, add the rule (an event Theographic lacks is added when Wikipedia has an article about it; verses from the article, checked against the BSB; a Theographic event covering it takes the Wikidata ID instead), with the Genesis 15:7–21 → "Covenant of the pieces" example, and add "events Theographic lacks" to Wikipedia's row in the sources table; verify the text matches the decisions schema's field names
- [ ] 3.2 In `agent/schemas/report.md`, add an "Events from Wikipedia" section (event, passage, link to the article); verify the conventions' report section points to it

## 4. Integration

- [ ] 4.1 Re-check Genesis 11 under the new rule, add any event it gains to `agent/decisions/genesis-11.yaml` and its report, run `openbook write genesis-11` and `openbook check`; verify both exit 0 and the diff holds only the new events, if any
