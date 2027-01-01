# Design

## Context

See proposal.md for why. A place's page gets its map from four parts:

- `internal/pages/place.go` gives the page its coordinates, and `coordinate_confidence`, as
  `just write` copied them into the place's note.
- `site/src/pages/places/[name].astro` writes a "Coordinates" row, whose "View map" link
  goes to OpenStreetMap, and adds `site/src/components/Map.astro`, the map's dialog, if the
  place has coordinates.
- `internal/mapdata` makes `places.json`: every place with coordinates, its kind, its
  outlines and how its map opens.
- `site/src/scripts/map.ts` takes over the OpenStreetMap link, fetches `/places.json`,
  finds the page's place by its address and draws every place, this one marked.

An event note lists its places in `location`, as links. `just check` checks each note
against its folder's schema in `internal/model`, such as `place.schema.yaml`, and files
against each other with the rules in `rules`. `just write` replaces every note except those
in `vault/borders/`, so a note written by anything else must live in a folder of its own.

## Goals / Non-Goals

**Goals:**

- Event maps reuse the place map, with no second dialog or script.
- Border notes have flat properties, and their own skill and log.
- `/add-chapter`, `just import` and `just write` stay unchanged.

**Non-Goals:**

- Labels inside outlines, or any shape not given by a description.
- Borders of chapters not yet imported.

## Decisions

### Event maps

**One map for places and events.** An event whose `location` has at least one place with
coordinates gets `marked`, the addresses of those places' pages, in its page's data, from
`internal/pages/event.go`. `site/src/pages/events/[name].astro` adds `Map.astro` when the
event has `marked`, and `Map.astro` passes it to the script as a data attribute. `map.ts`
marks the page's own place for a place page, and the `marked` places for an event page.
Alternative: a second dialog and script for events, rejected as a copy of the first.

**All the event's places in view.** An event map opens with `fitBounds` around its
marked places, with padding, and never closer than a place map's zoom (7.3). One place
alone opens as that place's map would. The "back" button returns to that view.

**Header.** An event map's header reads "Event · 2 places". A place map's is unchanged.

**Link without scripts.** The event's facts gain a "Map" row whose "View map" link goes
to OpenStreetMap at the centre of the marked places' bounds, at a zoom that fits them,
worked out in Go from the bounds' span. The script takes over that link as it does a
place's, so its selector stays the same.

### Border notes

**Folder and type.** `vault/borders/`, type `border`. A border has no page of its own.
Its file is named after the region's note, the chapter and the first verse, such as
`canaan-land-numbers-34-3.md`, unique even when one chapter describes a region twice.

**Properties.** In `internal/model/border.schema.yaml`:

| Property        | Value                                                 | Wikidata                |
| --------------- | ----------------------------------------------------- | ----------------------- |
| `aliases`       | its title, such as `Canaan (Numbers 34:3–12)`         | none: Obsidian's own    |
| `instance_of`   | `border`                                              | P31                     |
| `verses`        | verse links                                           | P958                    |
| `border_of`     | a place                                               | none: the project's own |
| `border_places` | three or more places, in the order the outline joins them, each listed once | none: the project's own |
| `sources`       | `Berean Standard Bible`                               | P248                    |

`location` is not reused for the places: a place's events are derived from it, and a
border is no event.

**Checks.** `just check` enforces the schema, which asks for at least three places. The
rule `rules/border_places.rego` reports a border whose `border_of` or any `border_places`
link has no note. Unlike other links, these may not dangle: borders are added only after
import.

### Border skill

**No decisions file and no command.** `/add-borders` writes the border notes itself, since
a note holds only what the agent decides. `just write` leaves `vault/borders/` alone.

**Skill.** `.claude/skills/add-borders/SKILL.md`, user-invoked only, like `/add-chapter`:

```
add-borders <book>-<chapter>

1. read      the chapter's note               missing → run /add-chapter first
2. write     vault/borders/*.md               following border.schema.yaml
3. check     just check                       until it finds no problem
4. log       docs/borders.md                  added or skipped, with doubts or the reason
```

The judgement is in the skill itself, apart from the chapter import's, which is in
`.claude/skills/add-chapter/SKILL.md`: what counts as a border description, which places it
includes and in what order, and to skip one the passage doesn't give enough to draw.

### Outlines on the site

**places.json.** A region with border notes has `outlines`: for each note in Bible order,
its verses' label and its places' coordinates in order. A note with a place lacking
coordinates is left out. The region's page has a "Borders" row linking to each border's
verses.

**Drawing.** `map.ts` has one GeoJSON source of polygons, a `fill` layer and a `line`
layer, below the places' names. A table in `site/src/lib/outlines.ts` gives each outline,
by its position in the list, a dash pattern, a line weight and a fill strength, all in the
places' colour, so outlines read in light and dark alike and overlapping fills stay apart;
past the table's end it repeats. No style is stored in the notes, so adding a border can
change the lines of those after it. A second hue was rejected: colour marks an entry's type
across the site. A list under the map has each outline's verses beside a sample of its
line; selecting one shows or hides it. The map opens fitted to the outlines when it has any.

## Risks / Trade-offs

- [A description's place is uncertain, such as Lasha] → The outline is only as good as
  its places. Each place's page gives OpenBible's confidence in its site, but the outline
  doesn't show which corner is in doubt.
- [Straight lines between distant places, such as Sidon to Gerar, cross land the text
  does not name] → It is what the text gives. The list names the verses, so the
  reader can read them.
- [Many outlines over one region] → Each can be hidden from the list.

## Migration Plan

Nothing to migrate: no border notes exist. Event maps appear on the next build.
Rollback is reverting the change; border notes, if any, are deleted with
`vault/borders/`.
