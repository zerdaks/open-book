# Proposal

> Status: proposal only. Specs, design and tasks wait until the pilot chapter of
> `establish-open-book` has been imported and reviewed, so that this change builds on
> real dates and periods.

## Why

`establish-open-book` gives event and period entries a timeline: a list in order of date.
A list shows what came first, but not how long things lasted, how far apart they were or
what overlapped. It also leaves out people, though the vault records when some of them
were born and died.

Test case: in the traditional chronology, Shem (Genesis 11:10–11) lives from 2446 to
1846 BC and Abraham is born in 1996 BC, so Shem is alive for Abraham's first 150 years.
The vault can hold those dates, but the site cannot show the overlap.

## What Changes

- **A timeline drawn to scale**, with periods and lifetimes as bars and events as points,
  labelled as traditional chronology like every other date.
- **Lifetimes** of people whose birth and death are both dated.
- **A timeline for each chapter**, showing the dated people, events and periods it
  involves, so that the reader sees them beside the text.
- **A timeline in person, event and period entries**, centred on the entry. The ordered
  list stays: it holds what has no date, and works without scripts.

A single timeline of the whole Bible is left out. It becomes useful once many chapters
have been imported, and can be proposed then. Other chronologies, such as a late date for
the Exodus, are left out too: they need new sources, and are closer to the attributed
claims of `add-interpretive-layer`.

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`.

### New Capabilities

- `timeline-layer`: timelines drawn to scale, where they appear and what they show.

### Modified Capabilities

- `reading-site`: chapter pages and person, event and period entries show their
  timelines.

## Impact

- Builds on the dates, the `follows` order and the full-screen view of
  `establish-open-book`. The vault model does not change, unless days are stored (see the
  open questions).
- Coverage will be uneven. Theographic dates all of its 501 events, but gives both a birth
  and a death year for only 46 of its 3,068 people.
- Dates are crowded: 187 of the events fall in the first century AD, so each timeline
  needs a range of its own rather than one shared scale.
- A drawing makes disputed dates look more certain than a list does, so the label must
  stay in view.
- Open questions for the design: whether the vault should store days as well as years,
  without which the events of Holy Week all fall on one point; how a period that is a
  lifetime, such as Theographic's "Lifetime of Abraham", avoids repeating the person's
  own bar; how an event with no date in the vault is shown, if at all; where a chapter's
  timeline sits on the page; and whether it is drawn when the site is built or by a
  script.
