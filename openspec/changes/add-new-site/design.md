# Design

## Context

See proposal.md for why. The old `cmd/site` wrote Markdown, which Astro's layouts wrapped. The
site's scripts and some of its styles find things by the shape of that Markdown's HTML.

## Goals / Non-Goals

**Goals:**

- Go decides what a page shows and in what order. Astro decides how it looks and writes the
  fixed words, such as "Mentioned in".
- Every commit passes lint and tests, and the site builds, with the pages rewritten so far.

**Non-Goals:**

- Tidying the styles and scripts. They change only where the new pages need it, and what no
  page uses any more is deleted, in the commit of the page that last used it.

## Decisions

**One JSON file per page, at the page's address.** `cmd/site` writes them to `site/src/data/`,
which Git ignores: `/people/` is `people.json`, `/bible/genesis/11/` is
`bible/genesis/11.json`, and `/` is `home.json`. It stops if the vault has a problem, and
replaces the whole folder, so that a deleted note leaves no page.

**One Astro page per kind.** `people/[name].astro` makes a page from each file in
`data/people/`. The structs' types are written by hand in `src/lib/`, each with its page.

**Pages are written as HTML, with classes.** The scripts then find things by class, not by
their place in the Markdown. A reader's choices keep their names in the browser,
`open-book:theme` and `open-book:hidden`.

**A verse carries its own margin.** `VerseText` gets the periods, events and related verses
beside it, by the old site's rules:

- An event is beside the first verse of each passage it covers in the chapter, with its range,
  such as "Tower of Babel (1–9)".
- A period is beside the first verse that any of its events covers.
- Several events or periods beside a verse are in the order of `EventsInOrder` and
  `PeriodsInOrder`, which the old site did not do.
- Related verses keep the note's order, each with its score, and with no link if the chapter
  is not in the vault.

Astro decides how many to show before "+12", since that is about space.

**The map's bar shows one type, and `internal/pages` chooses it**: settlement, then region,
then the first that is not "special". `Place` gets it as `Type`, in place of `Types`, since no
page shows the others.

**Credits comes straight from `CREDITS.md`**, which Astro renders. It needs no JSON.

**Each page is compared with `master` as it is built, and all of them again at the end.**
`tmp/compare/compare.sh` builds both sites and compares the text, links and addresses.
Screenshots compare the looks: light and dark, wide and narrow. The vault has one chapter, no
borders and no event inside another, so a made-up vault with those is compared too. None of it
is committed.

## Risks / Trade-offs

- [The site changes on `master` meanwhile] -> the branch is brought up to date before the last
  comparison.
- [One pull request is a lot to review] -> it has one commit for each group of tasks.

To go back after the merge, revert it.
