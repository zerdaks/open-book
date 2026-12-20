# Proposal

## Why

The map works out much of what it shows in the browser, from data passed along twice.
`site/src/pages/places.json.ts` reads back the place pages the build has just written,
trims names like "Haran (city)" and adds 38 hand-typed landmarks with a made-up verse
count of 50. `site/src/lib/places.ts` turns every place that is not a region into a
"town", so a river looks like a city. `zoom()` in `site/src/scripts/map.ts` guesses how
close to open by counting nearby places, most of them landmarks. The landmarks also
break the rule that map data comes from OpenStreetMap or Wikidata, never by hand.

## What Changes

1. **The build writes `places.json`.** `openbook site` writes one entry per place
   with coordinates, holding everything any map needs of it: its name without the
   qualifier, its coordinates, page address, kind, certainty, verse count, opening view
   and, for a region, its border outlines. `site/src/pages/places.json.ts` is removed.
   A place page's front matter keeps only what the page shows readers: its title, its
   type and certainty words, and whether it has a map.
2. **Dots vary by kind.** A YAML table beside the build code groups OpenBible.info's
   place types into five kinds, following Wikidata's classes: settlement, water,
   landform, structure and region. A place with no type the table lists is "other". The
   map draws each kind's dot in its own colour, a region or water as its name alone,
   and a place whose location is only possible as a hollow circle in its kind's colour.
3. **The landmarks go.** `site/src/data/landmarks.json`, the stand-in verse count and
   `zoom()` are removed. The map shows only imported places, ranked by their real verse
   counts. A place opens at the view the build gives it: any place but a region at one
   set zoom, a region with borders fitted to them, and a region without
   borders at one set, wider zoom.

Until more chapters are imported, the maps show few places: today the five of Genesis 11.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change skips specs.

## Impact

- Code: `internal/site` writes `places.json` and gains the kinds table; `cmd/openbook`
  saves it to `site/public/`; `site/src/scripts/map.ts` and `site/src/lib/places.ts`
  only draw what it holds, and the map builds its borders legend from the list in place
  of `site/src/layouts/Entry.astro`.
- Removed: `site/src/pages/places.json.ts`, `site/src/data/landmarks.json`, the name
  trimming and landmark merging in `site/src/lib/places.ts`, `zoom()`, `landmarkVerses`
  and `outlineBounds`.
- `places.json` is generated like the pages, into `site/public/`, so it is gitignored.
