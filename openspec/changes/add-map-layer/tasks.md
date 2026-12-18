# Tasks

## 1. Anchoring the place map (pull request 17)

- [x] 1.1 Enlarge the map dialog to 56rem by 36rem, within the window; verify on a desktop and a 390px frame that phones are unchanged
- [x] 1.2 Add a metric scale at the bottom left, muted like the credit; verify it shows "200 km" on Haran's map
- [x] 1.3 Add the Modern button, off by default, showing dashed country borders, country names and large cities in a muted colour; verify on Haran and Ur in light and dark mode, with the button on and off
- [x] 1.4 Add the crosshair button that flies the map back to where it opened, without changing the Modern button; verify after panning away on Haran's map
- [x] 1.5 Verify `just lint` and `just test` pass

## 2. Clearer places

- [x] 2.1 In `internal/site`, write `verse_count` in a place page's front matter beside `coordinates`, `kind` and `certainty`; verify with a test on the fixture vault
- [x] 2.2 Add `certainty` and `verseCount` to `Place` in `site/src/lib/places.ts` and pass them on in `places()`; verify with vitest tests for a place with both, a place with neither, and a landmark
- [x] 2.3 In `map.ts`, draw a `possible` place as a ring and every other place as a dot; verify by setting a fixture place to `possible` and checking its map in light and dark mode
- [x] 2.4 Show a one-line legend, a ring and "possible location", beside the scale only while a ring is on screen; verify it appears with the fixture's possible place in view and disappears when panned away
- [x] 2.5 In `map.ts`, rank overlapping names by verse count after the open place, with landmarks counting as 50, and enlarge names of places named in 100 verses or more; verify on Ur's map that Babylon's name is larger than Erech's and shows first where they collide
- [x] 2.6 Verify `just lint`, `just test` and `just build` pass, and that a place's map is otherwise unchanged

## Workflow follow-up

- Decide the proposal's remaining stages, the Jordan, event maps, journeys and relief,
  and add their design and tasks.
- The requirement "A place's map" in `establish-open-book` still says the map shows
  "land, water and places in the Bible only". Amend it before that change is archived.
