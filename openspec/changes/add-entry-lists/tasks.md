# Tasks

## 1. Verse counts in the vault

- [x] 1.1 Add `verse_count` to the property table in `agent/schemas/notes.md` (person, place; a positive whole number; Wikidata "none: Theographic's own count"); verify the row matches the design
- [x] 1.2 Add `verse_count` to the properties in `internal/vault/check.go` as a positive whole number on a person or place, with tests for a valid value, zero, a negative number, text and use on an event; verify `just test` passes
- [x] 1.3 In `internal/write`, write `verse_count` for a person or place as the number of distinct verse IDs across the `verses` of every Theographic record its decisions name, and nothing when it has none; add tests for one record, two records sharing verses (counted once) and no record; verify `just test` passes
- [x] 1.4 Run `openbook write genesis-11` and review the diff; verify that only `verse_count` lines are added, to the people and places that have a Theographic record, and that `openbook check` passes

## 2. List pages

- [x] 2.1 In `internal/site`, write `people/index.md` and `places/index.md`: one link per entry, highest `verse_count` first, then by readable name, entries without a count last; each line shows "named in N verses"; an opening line credits the counts to Theographic Bible Metadata across the whole Bible; verify with tests covering the order, ties, a missing count and an empty list
- [x] 2.2 Write `groups/index.md` in order of readable name; verify with a test, including an empty list
- [x] 2.3 Write `events/index.md` in the order of `Timeline("event")`, each event with `part_of` nested under its larger event when that is imported and at its own place otherwise, with its date when known and an opening "Traditional chronology" line; verify with tests for nesting, a missing larger event and an undated event
- [x] 2.4 Write `periods/index.md` in the order of `Timeline("period")`, with dates when known and the same opening line; verify with a test
- [x] 2.5 Add a section to the home page below the chapters linking to People, Places, Groups, Events and Periods; verify with a test on `indexPage`
- [x] 2.6 Run `just run`; verify that the home page links reach all five lists, that `/people/` puts Shem's count beside his name, and that `/sitemap.xml` lists the five pages

## 3. Presentation

- [x] 3.1 In `internal/site`, write the people and places counts as bare emphasis (`_277_`) instead of "named in 277 verses", and end the home page with one sentence linking to each list with its number of entries, such as "Browse 16 people, 5 places, 1 group, 20 events and 11 periods."; update the tests in `lists_test.go` and `site_test.go`; verify `just test` passes
- [x] 3.2 In `internal/site`, divide the events and periods lists by century, with a heading such as "20th century BC" before the first entry that starts in it and "Undated" before undated ones, parts staying under their larger event; verify with tests for BC and AD centuries, the 1st century on each side, an undated entry and a part from another century
- [x] 3.3 Add `site/src/layouts/List.astro`, which wraps a list page in `<article class="list" data-type="…">` with the type taken from the address as `Entry.astro` does, and use it for the five list pages; verify `npm run check` passes and the built pages carry the class and type
- [x] 3.4 Style the lists in `site/src/styles/site.css`: no bullets, names in their kind's colour, counts right-aligned in a muted column with tabular figures, dates in a muted fixed-width column as in the timeline, parts indented, century headings small and muted; verify with screenshots of each list at desktop and phone widths, in light and dark mode
- [x] 3.5 Set the home page's Browse sentence apart from the chapters above it, and let the home page use the width kept for margin notes on a narrow screen; verify with screenshots at desktop and phone widths

## 4. Filter

- [x] 4.1 Add a tested helper in `site/src/lib` that, given the rows of a list and the text typed, returns the rows to show: a row whose name contains the text, ignoring case and accents, and the larger events of a matching part; and the headings left with no row; verify `npm test` covers case, accents, a nested match and an empty result
- [x] 4.2 Add a search box to `List.astro`, hidden without scripts, and a script that applies the helper as the reader types, hides empty headings and says when nothing matches; verify `npm run lint` and `npm run check` pass, and in the browser that typing "nah" on the people list leaves both Nahors, and that with scripts disabled the box does not show and the whole list does

## 5. Alphabetical order

- [x] 5.1 Add a script and a tested helper in `site/src/lib` that re-sort a list's items by name and back on a button press, adding a heading for each first letter when sorted by name and hiding the century headings, with the button hidden when scripts do not run, on the people, places, events and periods lists; verify `npm test`, `npm run lint` and `npm run check` pass in `site/`
- [x] 5.2 On the events list, check that sorting by name flattens nested events and that sorting back restores the nesting and the century headings, and that the filter works in both orders; verify in the browser with `just run`, and with scripts disabled that the default order shows and the button does not

## 6. Integration

- [ ] 6.1 Run `just lint test` and `just build`; verify both pass and the built site holds `people/index.html`, `places/index.html`, `groups/index.html`, `events/index.html` and `periods/index.html`

## Workflow follow-up

- When Jacob's chapter is imported, decide whether his note names Theographic's "Israel" record as well as "Jacob", and record the decision.
- Archive the change after review. With `skip_specs: true`, archiving adds nothing to `openspec/specs/`.
