# Tasks

## 1. The build writes places.json

- [x] 1.1 In `internal/site`, return the places list beside the pages: one entry per place with coordinates, with `name` (the title without its qualifier), `coordinates`, `href`, `kind` (today's `kind()` pick for now), `certainty`, `verseCount` and, for a region, `outlines`, sorted by `href`; verify with a test of a settlement, a region with an outline and a place without coordinates, which is left out
- [x] 1.2 Have `openbook site` write the list to `site/public/places.json`, and gitignore that file; verify with a `cmd/openbook` test and that `just build` serves `/places.json` with the five places of Genesis 11
- [x] 1.3 Delete `site/src/pages/places.json.ts`, and have `places()` in `site/src/lib/places.ts` only add the landmarks to the fetched list, without trimming names, until task 3.3 removes them; verify with `site/src/lib/places.test.ts` and `npx astro check`
- [x] 1.4 Have `site/src/scripts/map.ts` read its outlines from its own entry in the list and build the borders legend's buttons when the map opens, with `lineStyle` as today; drop `data-outlines` and the legend markup from `site/src/layouts/Entry.astro`; verify with `npx vitest run` and, on a test vault holding Canaan's border, that the legend toggles each outline
- [x] 1.5 Leave in a place page's front matter only `title`, `description`, the type and certainty words and `map: true` for a place with coordinates, and have `Entry.astro` show the map from `map`; verify with `internal/site` tests and that `just build` still shows "View map" on Haran's page and not on Abraham's

## 2. Dots by kind

- [x] 2.1 Add `internal/site/kinds.yaml`, as in the design, embedded beside the code that reads it, with a depguard rule for its YAML import; give each list entry the first kind whose types it has, else `other`; verify with tests of a settlement on a hill, a well, a mountain, a place with only types the table lacks, and a place whose types include "special"
- [x] 2.2 Add the dot colours for landform, structure and other to `site/src/styles/site.css` as `light-dark()` properties beside `--water`, each checked against `--paper` in light and dark; verify with `just lint`
- [x] 2.3 In `site/src/scripts/map.ts`, draw each kind's dot in its colour, a smaller dot for other, a hollow circle in its kind's colour for a possible location, and a region's or water's name alone; show the ring legend for any possible place in view; update `Place` in `site/src/lib/places.ts` to the six kinds; verify with `npx astro check`, `npx vitest run` and on a test vault holding a settlement, a spring, a mountain and a possible place

## 3. Only imported places, at their own view

- [x] 3.1 Give each list entry a `view`: `bounds` around all a region's outlines, zoom 5 for a region without them, and zoom 7.3 for any other place, the constants in Go beside the kinds; verify with tests of each case
- [x] 3.2 Have `map.ts` open at its entry's `view`, fitting `bounds` with padding of 48, and remove `zoom()` and `outlineBounds` with its tests; verify with `npx vitest run` and that Haran's map opens at 7.3 and Canaan's fits its outline
- [x] 3.3 Delete `site/src/data/landmarks.json`, `landmarkVerses` and the landmark merging in `places()`, ranking names by `verseCount` alone, a place without one last; verify with `npx vitest run` and that `grep -rni landmark site/src` finds nothing

## 4. Integration

- [x] 4.1 Run `just check`, `just lint`, `just test` and `just build` on the vault, and in the dev server open Haran's map: it shows only Genesis 11's places, ranked by verse count, each kind in its colour, and opens at its view
