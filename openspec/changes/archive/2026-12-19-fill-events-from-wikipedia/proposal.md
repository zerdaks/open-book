# Proposal

## Why

Theographic is the vault's only source of events, and it records about 450 of them,
chosen for a dated timeline rather than as a full list of what happens in the Bible.
Moments the text dwells on, such as the covenant of Genesis 15, the covenant ceremony at
Sinai (Exodus 24) or the covenant at Shechem (Joshua 24), therefore never get an event
note, and the planned interpretive layer's concepts (covenant, among others) would have
no events to link to.

## What Changes

- **A second source for events.** When a chapter describes something happening that no
  Theographic event covers, and Wikipedia has an article about that happening, the agent
  adds it as an event. Example: Genesis 15:7–21 has no Theographic event; Wikipedia's
  "Covenant of the pieces" covers it, so the vault gets
  `vault/events/covenant-of-the-pieces.md`.
- **The test is the article.** A happening counts as an event only if Wikipedia has an
  article about it, so the agent does not decide by itself what is worth an event. The
  event's verses are those the article gives, checked against the Berean Standard Bible.
- **No duplicates.** If a Theographic event already covers the happening, such as "The
  Last Supper" for Luke 22, the agent adds the article's Wikidata ID to that event
  instead of creating a second one.
- **`agent/conventions.md`**: the rule above, with its example; Wikipedia's row in the
  sources table adds "events Theographic lacks".
- **Decisions file**: an event can be listed with a Wikidata ID and its verses, and no
  Theographic ID.
- **`openbook write`** creates that event's note from the decision: its verses, its
  Wikidata ID, and Wikipedia and Wikidata as its sources. It has no date, participants
  or location, since those come only from Theographic.
- **The report** lists every event added this way, with its article, for review.

Not changing: people, places, groups, periods and dates. Groups were considered and
left out: TIPNR already lists the peoples the text names, such as the Philistines, so
they are not the gap that events are.

## Capabilities

### New Capabilities

None: this project keeps no specs (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

- `agent/conventions.md`, `agent/schemas/report.md`
- `internal/write/decisions.yaml`, `decisions.go`, `records.go`, `annotation.go`,
  `write.go` and their tests
- `CREDITS.md` only if its wording of Wikipedia's use needs to widen
- Risk: the agent picks an article that is not about the passage, or verses wider than
  the article supports. The report lists each such event with its article so that
  review catches it.
