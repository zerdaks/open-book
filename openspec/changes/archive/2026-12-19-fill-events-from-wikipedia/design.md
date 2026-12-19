# Design

## Context

See proposal.md for why. Today every event note is written from a Theographic record:
`records.check` requires an event's `theographic` ID to exist, `facts.event` reads its
participants, location, verses and dates from that record, and `entitiesToWrite` picks a
chapter's events from the brief's Theographic events. An event's `wikidata` ID is
already allowed and matched (`matchNotes`), so adding one to a Theographic event needs no
code. The vault's rule that every fact comes from a published source, never from the
agent's own knowledge, still holds: the new events' facts come from a Wikipedia article.

## Goals / Non-Goals

**Goals:**

- An event can exist with no Theographic record, its verses and identity taken from a
  Wikipedia article and its Wikidata item.
- Such an event is written, matched and re-written like any other, whichever chapter
  is imported first.

**Non-Goals:**

- Dates, participants, locations or `follows` for these events: no source the vault uses
  states them in a form code can read.
- Fetching or parsing Wikipedia in code. The agent reads the article; code checks the
  decision's form.
- Groups and periods.

## Decisions

- **Two new decision fields, for events only.** `wikipedia`: the article's title, such as
  `Covenant of the pieces`. `passage`: the verses the article gives, as one or more OSIS
  ranges, such as `Gen.15.7-21` or `Exod.24.1-Exod.24.11`. An event with `wikipedia`
  needs `passage` and `wikidata`; `needs_one_of` becomes `[theographic, tipnr,
  wikipedia]`. The schema's `needs` takes a list for this. Alternative considered:
  `wikidata` alone as the event's ID, with verses read from Wikidata; rejected because
  Wikidata's items for biblical episodes rarely state their verses.
- **The title is kept in the decisions, not the note.** The note records `wikidata`,
  which leads to the article, and lists Wikipedia among its `sources`; the title in the
  decisions file is for review and the report. Alternative considered: a `wikipedia`
  property on the note, which duplicates what the Wikidata item already links.
- **`passage` makes the event part of every chapter it covers.** `entitiesToWrite` adds
  each decided event whose passage touches the chapter being written, beside those the
  brief's Theographic events give. So an event over Exodus 19–24 is written by whichever
  of those chapters is imported, and the same note comes out each time.
- **`openbook write` checks what it can.** Each passage range must parse, lie within one
  book, run forwards, and name verses the Berean Standard Bible has; an event with
  `wikipedia` and a `theographic` ID is refused, since a Theographic event takes the
  Wikidata ID instead. Whether the article really covers the passage is judgement, left
  to the report and review.
- **The note.** `facts.event` writes `verses` from the passage instead of from the
  Theographic record; no `part_of`, `participant`, `location`, `follows` or dates.
  `provenance` lists Wikipedia (new source constant) when the entity has `wikipedia`.
  With no date, the events list shows it under Undated, ordered by its first verse.
- **The note is named after the article.** The readable name must be one a source uses,
  and for these events the source is the article, so `Covenant of the pieces` gives
  `events/covenant-of-the-pieces.md`. Alternative considered: a name of the agent's
  own, which the rule that names come from sources forbids.
- **The report gains a section**, "Events from Wikipedia": each event added, its
  passage and a link to its article. A Wikidata ID added to a Theographic event goes
  under Lookups, as identifications already do.

## Risks / Trade-offs

- [The agent picks an article not about the passage, or a passage wider than the
  article gives] → the report lists every such event with its link; review checks it.
- [Uneven coverage: Wikipedia has articles for famous episodes and not for minor ones]
  → accepted; the test is meant to keep minor happenings out.
- [Two chapters' decisions files name the same event] → already handled: an entity is
  decided once for the whole vault and referred to by name elsewhere.
- [An undated event is listed apart from the dated ones] → accepted; inventing a date
  would break the sourcing rule.

## Migration Plan

No existing note changes by itself. Genesis 11, the only imported chapter, is re-checked
under the new rule as part of the tasks, and any event it gains is reviewed like an
import.
