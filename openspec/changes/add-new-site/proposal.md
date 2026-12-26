# Proposal

## Why

`internal/pages` and `internal/mapdata` work out what almost every page of the site shows,
but nothing uses them. The site still comes from old code, which writes Markdown. Building it
from the new packages lets us delete that code.

## What Changes

The site is rewritten in place, on one branch, with a commit for each group of tasks. It keeps
its addresses, looks and behaviour. The live site is built from `master`, so it does not change
until the pull request is merged.

```
vault/ --> internal/notes --> internal/pages   --> cmd/site --> JSON --> site/
                          --> internal/mapdata -->
```

1. **Data**: `cmd/site` checks the vault, then writes a JSON file for each page, and
   `places.json` for the maps. The old code is deleted.
2. **Home**
3. **Lists**, with search and sorting
4. **Chapter**
5. **Chapter margin**: related verses, events and periods, and the show and hide buttons
6. **Person**, with the family tree
7. **Place**, with the map
8. **Group**
9. **Event and period**
10. **Credits and the sitemap**
11. **Finish**: compare every page with `master`, and delete anything that no page uses any more

The header, footer, dark mode and privacy page stay as they are.

Twelve differences from the old site are kept, and no others:

- The events and periods of a person or group are two lists, not one.
- The previous and next chapters are those of the Bible, without a link if they are not in
  the vault. The old site links to the nearest ones that are.
- Each verse of a border has its own link. The old site has one link, to the first verse.
- The map draws a place of type "structure" as a structure. The old site draws it as "other".
- An event or period has no "Mentioned in" list. The old site shows one if a verse links to it.
- A place with a confidence of 0 does not show it. The old site shows "0 out of 1000".
- Entries with the same name and count, in the lists of people, places and groups, can be in a
  different order.
- An event or period with no date is last. The old site puts it right after the one it follows.
- The column of dates is as wide for events as for periods, in the lists and the timelines. On
  the old site it is narrower for events, so a date such as "1491 BC to 1490 BC" takes two lines
  and can overlap the next one.
- Events or periods beside the same verse are in order of date, as in their lists. On the old
  site they are in order of their file names.
- The bar of a place's map shows every type of the place, such as "Region · Settlement". The old
  site shows one, and never "special".
- On a phone, the words in that bar are on their own row, below its buttons. On the old site they
  share a row, and long words squeeze the buttons.

Left out: new features, such as the maps of events in `add-map-layer`, and the old code behind
`just import`, `just write` and `just borders`.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Rewritten: `cmd/site` and the pages in `site/`.
- Added to `internal/pages`: the chapter margin.
- Deleted: `internal/site` and `internal/graph`. `internal/vault`, `internal/library` and
  `internal/legacybrief` stay, since importing and writing chapters use them.
- `justfile`, CI, the deploy workflow and the dependencies stay as they are.
