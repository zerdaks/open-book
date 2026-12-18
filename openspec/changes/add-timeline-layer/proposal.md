# Proposal

> Status: proposal only. Specs, design and tasks are not written yet.

## Why

`establish-open-book` gives event and period entries a timeline, and `add-entry-lists`
lists every event and period in order of date. Lists show what came first, and a
period's dates, but not how long lives lasted or which overlapped: the reader has to work
it out from the numbers. People, whose birth and death the vault records, appear in
neither in order of date.

Test case: in the traditional chronology, Shem (Genesis 11:10–11) lives from 2446 to
1846 BC and Abraham is born in 1996 BC, so Shem is alive for Abraham's first 150 years,
and Eber outlives Abraham. The vault holds those dates, but the site cannot show the
overlap.

## What Changes

- **Lifetimes drawn to scale**: a bar from birth to death for each person whose birth
  and death are both dated, and a bar for each period, on a scale of years, labelled as
  traditional chronology like every other date.
- **On a person's page**, their lifetime among the lifetimes that overlap it, so that a
  reader sees who was alive at the same time.
- **On a chapter's page**, the lifetimes of the dated people it names and the periods it
  involves.
- **One bar per life.** Theographic records most lifetimes three times: the person's
  dates, a "Lifetime of X" period, and birth and death events. In Genesis 11, 10 of the
  11 periods are lifetimes and 19 of the 20 events are births or deaths. Each life is
  drawn once, from the person's dates.

Left out:

- **Events as points on the scale.** Their order is in the events list and the existing
  timelines, and most dated events so far are the births and deaths the bars already
  show.
- **A single timeline of the whole Bible.** It becomes useful once many chapters have
  been imported, and can be proposed then.
- **Other chronologies**, such as a late date for the Exodus. They need new sources, and
  are closer to the attributed claims of `add-interpretive-layer`.

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`.

### New Capabilities

- `timeline-layer`: lifetimes and periods drawn to scale, where they appear and what
  they show.

### Modified Capabilities

- `reading-site`: person and chapter pages show the lifetimes that concern them.

## Impact

- Builds on the dates and the full-screen view of `establish-open-book`, and on the
  family tree's split between data written by `internal/site` and a drawing script. The
  vault model does not change, unless lifetimes are linked to their people (below).
- Coverage will be uneven. Theographic gives both a birth and a death year for only 46 of
  its 3,068 people.
- A drawing makes disputed dates look more certain than a list does, so the label must
  stay in view.
- Open questions for the design: how a "Lifetime of X" period is matched to its person,
  by equal dates or by a stored link from the period; whether the periods list of
  `add-entry-lists` also leaves those periods out; how many overlapping lifetimes a
  person's page shows; and whether the drawing still reads without scripts, or falls
  back to the dates as text.
