# Proposal

## Why

`internal/pages` and `internal/mapdata` work out what almost every page of the site shows,
but nothing uses them. The live site still comes from the old code, which writes Markdown.
A new site built from the new packages lets us delete that code.

## What Changes

The new site is built in its own folder, `new-site/`, beside `site/`. It has the same
addresses, looks and behaviour as the old one, and remembers a reader's dark mode and hidden
annotations under the same names.

It is all one pull request. Merging it is the switch: the live site does not change until then.

```
vault/ --> internal/notes --> internal/pages   --> cmd/pages --> JSON --> new-site/
                          --> internal/mapdata -->
```

Each of these is a task, with a commit of its own:

1. **Data**: a new command, `cmd/pages`, checks the vault, then writes a JSON file for each
   page, and `places.json` for the maps. The script that compares the two sites, and a
   made-up vault for it, come with it.
2. **Frame**: the header, footer, colours and dark mode that every page shares. `just` and
   CI also lint, check and test `new-site/` from here on.
3. **Home**
4. **Lists**: people, places and groups, then events and periods, with search and sorting.
5. **Chapter**: the verses, with their links and highlights, and the previous and next
   chapters.
6. **Chapter margin**: related verses, events and periods, and the show and hide buttons.
   `internal/pages` gets the margin's data first.
7. **Person**, with the family tree.
8. **Place**, with the map. `internal/pages` chooses the type that the map's bar shows.
9. **Group**
10. **Event and period**
11. **Credits, privacy and the sitemap**
12. **Switch**: compare every page with the old site, then delete the old code, the
    comparison script and the made-up vault. `new-site/` becomes `site/`.

Eight differences from the old site are kept, and no others:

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

The styles and scripts are copied from the old site a page at a time, changing only what the
new pages need.

The comparison covers the text, links and addresses of every page, and how each kind of page
looks: light and dark, wide and narrow. The vault has one chapter, no borders and no event
that is part of another, so a made-up vault with those is compared too.

Left out:

- New features, such as the maps of events in `add-map-layer`.
- The old code behind `just import`, `just write` and `just borders`.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- New: `cmd/pages`, `new-site/`, and the chapter margin and the map bar's type in
  `internal/pages`.
- New until the last task: `compare/`, with the comparison script and the made-up vault.
- Deleted in the last task: the old `site/`, `cmd/site`, `internal/site` and `internal/graph`,
  which only `internal/site` uses. `internal/vault`, `internal/library` and
  `internal/legacybrief` stay, since importing and writing chapters use them.
- Changed: `justfile`, CI, `.gitignore` and `.golangci.yml`. The deploy workflow stays as it
  is, since the new site ends up in the same folder.
- Dependencies: none new. `new-site/` uses the old site's.
