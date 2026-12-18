# Tasks

## 1. Verse counts in the vault

- [x] 1.1 Add `verse_count` to the property table in `agent/schemas/notes.md` (person, place; a positive whole number; Wikidata "none: Theographic's own count"); verify the row matches the design
- [x] 1.2 Add `verse_count` to the properties in `internal/vault/check.go` as a positive whole number on a person or place, with tests for a valid value, zero, a negative number, text and use on an event; verify `just test` passes
- [x] 1.3 In `internal/write`, write `verse_count` for a person or place as the number of distinct verse IDs across the `verses` of every Theographic record its decisions name, and nothing when it has none; add tests for one record, two records sharing verses (counted once) and no record; verify `just test` passes
- [x] 1.4 Run `openbook write genesis-11` and review the diff; verify that only `verse_count` lines are added, to the people and places that have a Theographic record, and that `openbook check` passes

## 2. List pages

- [ ] 2.1 In `internal/site`, write `people/index.md` and `places/index.md`: one link per entry, highest `verse_count` first, then by readable name, entries without a count last; each line shows "named in N verses"; an opening line credits the counts to Theographic Bible Metadata across the whole Bible; verify with tests covering the order, ties, a missing count and an empty list
- [ ] 2.2 Write `groups/index.md` in order of readable name; verify with a test, including an empty list
- [ ] 2.3 Write `events/index.md` in the order of `Timeline("event")`, each event with `part_of` nested under its larger event when that is imported and at its own place otherwise, with its date when known and an opening "Traditional chronology" line; verify with tests for nesting, a missing larger event and an undated event
- [ ] 2.4 Write `periods/index.md` in the order of `Timeline("period")`, with dates when known and the same opening line; verify with a test
- [ ] 2.5 Add a section to the home page below the chapters linking to People, Places, Groups, Events and Periods; verify with a test on `indexPage`
- [ ] 2.6 Run `just run`; verify that the home page links reach all five lists, that `/people/` puts Shem's count beside his name, and that `/sitemap.xml` lists the five pages

## 3. Alphabetical order

- [ ] 3.1 Add a script and a tested helper in `site/src/lib` that re-sort a list's items by name and back on a button press, with the button hidden when scripts do not run, on the people, places, events and periods lists; verify `npm test`, `npm run lint` and `npm run check` pass in `site/`
- [ ] 3.2 On the events list, check that sorting by name flattens nested events and that sorting back restores the nesting; verify in the browser with `just run`, and with scripts disabled that the default order shows and the button does not

## 4. Integration

- [ ] 4.1 Run `just lint test` and `just build`; verify both pass and the built site holds `people/index.html`, `places/index.html`, `groups/index.html`, `events/index.html` and `periods/index.html`

## Workflow follow-up

- When Jacob's chapter is imported, decide whether his note names Theographic's "Israel" record as well as "Jacob", and record the decision.
- Archive the change after review. With `skip_specs: true`, archiving adds nothing to `openspec/specs/`.
