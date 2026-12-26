# Design

## Context

See proposal.md for why. The old site gets Markdown from `cmd/site`, and Astro's layouts wrap
it. Its scripts and some of its styles find things by the shape of that Markdown's HTML.

`internal/pages` has a struct for every page but credits and privacy, which need no data, and
`internal/mapdata` has the places. Only the chapter's margin is missing.

## Goals / Non-Goals

**Goals:**

- Go decides what a page shows and in what order. Astro decides how it looks and writes the
  fixed words, such as "Mentioned in".
- Every commit passes lint and tests, those of `new-site/` too, and both sites build until the
  last one.

**Non-Goals:**

- Tidying the old styles and scripts.
- Sharing code between `site/` and `new-site/`.

## Decisions

**One JSON file per page, at the page's address.** `cmd/pages` writes them to
`new-site/src/data/`, and `places.json` to `new-site/public/`:

| Page | File |
| --- | --- |
| `/` | `home.json` |
| `/people/` | `people.json` |
| `/people/abraham/` | `people/abraham.json` |
| `/bible/genesis/11/` | `bible/genesis/11.json` |

It runs `Check` first and stops if the vault has a problem. It then removes the old JSON, so
that a deleted note leaves no page. Git ignores the files. One big file was the alternative,
but separate ones are easier to read and compare.

**One Astro page per kind.** `people/[name].astro` makes a page from each file in
`data/people/`. The structs' types are written by hand in `src/lib/`, each with its page.

**Pages are written as HTML, with classes.** The copied scripts then find things by class, not
by their place in the Markdown. The functions in `src/lib/` and their tests are copied as they
are. A reader's choices keep their names in the browser, `open-book:theme` and
`open-book:hidden`, so they survive the switch.

**A verse carries its own margin.** `VerseText` gets the periods, events and related verses
beside it, by the old site's rules:

- An event is beside the first verse of each passage it covers in the chapter, with its range,
  such as "Tower of Babel (1–9)".
- A period is beside the first verse that any of its events covers.
- Related verses keep the note's order, each with its score, and with no link if the chapter
  is not in the vault.

Astro decides how many to show before "+12", since that is about space.

**The map's bar shows one type, as today, and `internal/pages` chooses it**: settlement, then
region, then the first that is not "special". `Place` gets it as `Type`, in place of `Types`,
since no page shows the others.

**Credits comes straight from `CREDITS.md`**, which Astro renders. It needs no JSON.

**Each page is compared as it is built, and all of them again in the last task.** A script in
`compare/` builds both sites, and compares the text, links and addresses of the pages that the
new one has so far. It does so for the vault and for a made-up one, in `compare/vault/`, which
both commands can take as an argument. Both are committed, so that every task uses the same
ones, and the last task deletes them. Screenshots compare the looks: light and dark, wide and
narrow.

## Risks / Trade-offs

- [The vault has one chapter, no borders and no event inside another] -> the made-up vault has
  several chapters with a gap between them, borders, nested events, and a verse with no text.
- [The old site changes on `master` while the new one is built] -> the branch is brought up to
  date before the last comparison, which finds it.
- [One pull request is a lot to review] -> it has one commit for each group of tasks,
  to review one at a time.
- [`just` and CI do not cover `new-site/` until it becomes `site/`] -> its own lint, type check,
  format check and tests are run in its folder before each commit.

## Migration Plan

The last commit deletes `site/`, renames `new-site/` to `site/`, and points `just run` and
`just build` at `cmd/pages`. Merging the pull request is the switch: the deploy workflow then
runs `just build` and publishes `site/dist`, so it stays as it is. To go back, revert the merge.
