# Design

## Context

See proposal.md for why. A place's page gets its map from three parts:

- `internal/site/entry.go` writes the page. `mapFields` puts `coordinates`, `kind`,
  `certainty` and `verse_count` in its front matter, and `facts` writes a "Coordinates"
  row whose "View map" link goes to OpenStreetMap.
- `site/src/layouts/Entry.astro` adds the map's dialog when the front matter has
  `coordinates`.
- `site/src/scripts/map.ts` takes over the OpenStreetMap link, fetches `/places.json`,
  finds the page's place by its address and draws every place, this one marked.

An event note lists its places in `location`, as links. The vault check
(`internal/vault/check.go`) enforces the properties in `internal/vault/notes.yaml`, the
schema `formalize-schemas` introduces, and one note type per top-level folder.
`just write` builds every note's front matter from the decisions files, so a note
written by anything else must live in a folder of its own.

## Goals / Non-Goals

**Goals:**

- Event maps reuse the place map, with no second dialog or script.
- Border notes have flat properties, and their own writer, decisions and skill.
- `/add-chapter`, `just import` and `just write` stay unchanged.

**Non-Goals:**

- Labels inside outlines, or any shape not given by a description.
- Borders of chapters not yet imported.

## Decisions

### Event maps

**One map for places and events.** `mapFields` gains an event branch: an event whose
`location` has at least one place with coordinates gets `marked`, the addresses of
those places' pages, in its front matter. `Entry.astro` shows the dialog when the page
has `coordinates` or `marked`, and passes `marked` to the script as a data attribute.
`map.ts` marks the page's own place for a place page, and the `marked` places for an
event page. Alternative: a second layout and script for events, rejected as a copy of
the first.

**All the event's places in view.** An event map opens with `fitBounds` around its
marked places, with padding, and never closer than a place map's zoom (7.3). One place
alone opens as that place's map would. The "back" button returns to that view.

**Header.** An event map's header reads "Event · 2 places". A place map's is unchanged.

**Link without scripts.** The event's facts gain a "Map" row whose "View map" link goes
to OpenStreetMap at the centre of the marked places' bounds, at a zoom that fits them,
worked out in Go from the bounds' span. The script takes over that link as it does a
place's, so its selector stays the same.

### Border notes

**Folder and type.** `vault/borders/`, type `border`, added to `noteTypes`. It is not
an annotation type, so it has no entry page and no `sources` requirement beyond its
own row. Name: `<region>-<chapter>-<first verse>`, such as `canaan-genesis-10-19`,
unique even when one chapter describes a region twice.

**Properties.** Added to `internal/vault/notes.yaml` only; `check.go` reads them from it:

| Property        | Value                                         | Wikidata                    |
| --------------- | --------------------------------------------- | --------------------------- |
| `instance_of`   | `border` (row extended to `border`)           | P31, Q133346 border         |
| `border_of`     | a place                                       | none: the project's own     |
| `border_places` | places, in the order the outline joins them   | none: the project's own     |
| `verses`        | verse links (row extended to `border`)        | P958                        |
| `style`         | a whole number above 0                        | none: the project's own     |
| `sources`       | `Berean Standard Bible` (row extended)        | P248                        |

`location` is not reused for the places: the graph derives a place's events from it,
and a border is no event. `aliases` holds "Canaan (Genesis 10:19)".

**Check.** A new `checkBorder` reports a border note whose `border_of` or any
`border_places` link has no note, that has fewer than three places, or whose `style`
another border note of its region shares. Unlike other links, these may not dangle:
borders are added only after import, so every place exists.

### Border decisions and command

**Decisions file.** `agent/borders/<chapter>.yaml`, whose shape is the schema
`internal/borders/borders.yaml`, beside the code that enforces it and built into
`openbook`, written like `formalize-schemas`' `decisions.yaml`: each
region maps to a list of descriptions, each with `verses` (verse numbers) and `border_places`
(readable names), and a `description` says what is not mechanical, such as the places
being in the order the outline joins them:

```yaml
Canaan:                 # the region's readable name
  - verses: [19]
    border_places: [Sidon, Gerar, Gaza, Sodom, Gomorrah, Admah, Zeboiim, Lasha]
```

Readable names are resolved to note names through `write.ReadDecisions`, the reader
`just write` uses, so the two never disagree on a name. Alternative: note names in the
file, rejected because the agent never writes note names elsewhere.

**Command.** `cmd/borders`, a small program of its own rather than a subcommand of
`openbook`, run by `just borders <chapter>`. It:

1. refuses the chapter if it has no chapter note or no decisions file;
2. checks the chapter's borders file against the schema, then stops on any name no
   decisions file gives or a description with fewer than three places: checks that
   need other files, which stay in code;
3. writes each description's note, keeping an existing note's `style` and giving a new
   one the lowest number its region's other border notes do not use;
4. deletes the chapter's border notes that are no longer in the file;
5. exits 1 on a problem it lists, 2 if it cannot run, and then changes nothing, as
   `openbook write` does.

It lives in a new package, `internal/borders`, and uses `internal/write`'s formatting
helpers and decisions reader rather than copying them.

**Skill.** `.claude/skills/add-borders/SKILL.md`, user-invoked only, like
`/add-chapter`:

```
add-borders <book>-<chapter>

1. read      the rules below, the chapter note
2. decide    agent/borders/<chapter>.yaml   Claude
3. write     just borders <chapter>         tool
4. check     just check                     tool
```

The judgement goes in a "Rules" section of the skill itself, not in
`agent/conventions.md`, which stays the chapter import's alone: what counts as a border
description, which places it includes, in what order, and that a passage naming fewer
than three places is left out.

### Outlines on the site

**Front matter.** For a region with border notes, `mapFields` adds `outlines`: for each
note in Bible order, its verses' label, its style and its places' coordinates in order.
A note with a place lacking coordinates is left out. The page's facts gain a "Borders"
row linking each label to its verses.

**Drawing.** `map.ts` adds one GeoJSON source of polygons, a `fill` layer and a `line`
layer, below the places' names. A style table maps `style` to a dash pattern, a line
weight and a fill strength, all in the places' colour, so outlines read in light and
dark alike and overlapping fills stay apart; past the table's end it repeats. A second
hue was rejected: colour marks an entry's type across the site. The legend lists each
outline's verses beside a sample of its line; selecting one toggles its visibility
through a filter on its style. The map opens fitted to the outlines when it has any.

## Risks / Trade-offs

- [A description's place is uncertain, such as Lasha] → The outline is only as good as
  its places. Possible locations keep their ring on the map, so the reader sees which
  corner is in doubt.
- [Straight lines between distant places, such as Sidon to Gerar, cross land the text
  does not name] → It is what the text gives. The legend names the verses, so the
  reader can read them.
- [Many outlines over one region] → Each can be hidden from the legend.

## Migration Plan

Nothing to migrate: no border notes exist. Event maps appear on the next build.
Rollback is reverting the change; border notes, if any, are deleted with
`vault/borders/`.
