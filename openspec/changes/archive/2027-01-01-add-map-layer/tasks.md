# Tasks

## 1. Event maps

- [x] 1.1 **Won't do:** ~~In `internal/pages/event.go`, give an event with a located place `marked`, and the centre and zoom of its OpenStreetMap link; verify with new cases in `event_test.go` for no place, one place, several places and a place without a note~~
- [x] 1.2 **Won't do:** ~~In `site/src/pages/events/[name].astro`, add the "Map" row and `Map.astro` for an event with `marked`; in `Map.astro`, pass the addresses to the script and write the "Event · N places" header; add the fields to `site/src/lib/event.ts`; verify with `just lint`~~
- [x] 1.3 **Won't do:** ~~In `site/src/scripts/map.ts`, mark the event's places and open fitted to them, never closer than 7.3; put the bounds and zoom logic in `site/src/lib/` with Vitest cases, and verify with `just test`~~
- [x] 1.4 **Won't do:** ~~Run `just run` and open "Abraham enters Canaan": the map marks its seven places with all of them in view, and its link without scripts opens OpenStreetMap on them~~

## 2. Border notes in the vault

- [x] 2.1 Add the `borders` folder and the `border` type, with its properties in `internal/model/border.schema.yaml` and its Go type in `internal/model/border.go`; verify with `border_test.go`
- [x] 2.2 Ask for at least three places in the schema, and add the rule `rules/border_places.rego` for a region or place without a note; verify with rule tests
- [x] 2.3 Run `just check` on the current vault and verify it still reports nothing

## 3. Skill

- [x] 3.1 Write `.claude/skills/add-borders/SKILL.md`, user-invoked only, with the four steps of the design, logging to `docs/borders.md`; verify it appears in the skill list and refuses an unimported chapter
- [x] 3.2 Put the judgement in the skill, not in `/add-chapter`: what counts as a description, its places and their order, and when to skip one

## 4. Outlines on the site

- [x] 4.1 In `internal/mapdata`, give a region with border notes `outlines` in Bible order, leaving out any with a place lacking coordinates, and in `internal/pages/place.go`, a "Borders" row linking to each border's verses; verify with `mapdata_test.go` and `place_test.go`
- [x] 4.2 In `site/src/scripts/map.ts`, draw the outlines as closed shapes, below the names, and open fitted to them; put the line styles and outline building in `site/src/lib/outlines.ts` with Vitest cases, and verify with `just test`
- [x] 4.3 In `map.ts`, list each outline's verses under the map with a sample of its line, and toggle it on selection; verify with `just lint`

## Workflow follow-up

- Import Genesis 10, then run `/add-borders genesis-10` for the first real outline.
- Archive the change after review.
