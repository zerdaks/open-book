# Tasks

## 1. Event maps

- [ ] 1.1 In `internal/site/entry.go`, give an event with a located place `marked` front matter and a "Map" row linking to OpenStreetMap around its places; verify with new cases in `entry_test.go` for no place, one place, several places and an unimported place
- [ ] 1.2 In `site/src/layouts/Entry.astro`, show the map dialog for a page with `marked`, pass the addresses to the script and write the "Event · N places" header; verify with `just lint`
- [ ] 1.3 In `site/src/scripts/map.ts`, mark the event's places and open fitted to them, never closer than 7.3; put the bounds and zoom logic in `site/src/lib/` with Vitest cases, and verify with `just test`
- [ ] 1.4 Run `just run` and open "Abraham enters Canaan": the map marks Canaan and Haran with both in view, and its link without scripts opens OpenStreetMap on both

## 2. Border notes in the vault

- [x] 2.1 Add the `borders` folder and `border` type to `internal/vault/check.go`, and the `border_of`, `border_places` and `style` properties, extending `verses` and `sources` to borders, to `internal/vault/notes.yaml`; verify with `check_test.go` cases for a valid border note and each wrong value form
- [x] 2.2 Add `checkBorder`: a missing region or place note, fewer than three places, and a style shared within a region; verify with a `check_test.go` case for each
- [x] 2.3 Run `just check` on the current vault and verify it still reports nothing

## 3. Border decisions and command

- [x] 3.1 Write `internal/borders/borders.yaml`, embedded in `internal/borders`, as a schema in the form of `formalize-schemas`' `decisions.yaml`; verify the design's example passes it and a file with a missing `places`, a verse that is not a number or an unknown field fails
- [x] 3.2 In `internal/borders`, read a chapter's borders file, check its shape against `internal/borders/borders.yaml`, and resolve its names through `write.ReadDecisions`; verify with tests for a valid file, a misshapen one, an unknown name and a missing chapter
- [x] 3.3 Write each description's note, keep existing styles, give new ones the lowest free number and delete notes no longer listed; verify with tests for a first write, a second description, a re-run and a removal, and that no other note changes
- [x] 3.4 Add `cmd/borders/main.go`, its own small program rather than an `openbook` subcommand, with the same exit codes as `write`, and a `just borders` target in the `vault` group; verify with `main_test.go` cases and `just --list`

## 4. Skill

- [x] 4.1 Write `.claude/skills/add-borders/SKILL.md`, user-invoked only, with the four steps of the design; verify it appears in the skill list and refuses an unimported chapter
- [x] 4.2 Add a "Rules" section to the skill, not to `agent/conventions.md`: what counts as a description, its places and their order, and the three-place minimum; verify every rule in it is checked by `just borders` or `just check`, or is a judgement

## 5. Outlines on the site

- [x] 5.1 In `internal/site/entry.go`, give a region with border notes `outlines` front matter in Bible order, leaving out any with a place lacking coordinates, and a "Borders" row linking each to its verses; verify with `entry_test.go` cases for one outline, two, and one incomplete
- [x] 5.2 In `site/src/scripts/map.ts`, draw the outlines as closed lines with the style table, below the names, and open fitted to them; put the style table and outline building in `site/src/lib/` with Vitest cases, and verify with `just test`
- [x] 5.3 In `Entry.astro` and `map.ts`, list each outline's verses in the legend with a sample of its line, and toggle it on selection; verify with `just lint`

## 6. Integration

- [ ] 6.1 With a test vault holding Canaan and the places of Genesis 10:19 with coordinates, run `just borders`, `just check` and `just build`, and verify Canaan's map draws the outline from Sidon to Lasha and back, and that a second description keeps the first's style

## Workflow follow-up

- Import Genesis 10, then run `/add-borders genesis-10` for the first real outline.
- Archive the change after review.
