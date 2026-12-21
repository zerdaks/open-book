# Design

## Context

See proposal.md for why. Today:

- A place's decision in `agent/decisions/<chapter>.yaml` holds `theographic`, `tipnr`,
  `openbible`, `site` and `wikidata`, all chosen by the agent. `internal/write` reads the
  OpenBible.info place from `openbible` for types and coordinates, and writes `tipnr_id`
  and `wikidata` to the note.
- `TheographicPlace` in `internal/sources` reads `openBibleUri` but nothing uses it, and
  `AncientPlace` does not read `linked_data`.
- OpenBible.info's `linked_data` names its sources only by key: `s3b25cf` holds TIPNR names
  and `s7cc8b2` Wikidata IDs, each as `id` or, for several, `ids`.
- OpenBible.info gives TIPNR names in the form `Haran@Gen.11.31`. TIPNR's own are
  `Haran@Gen.11.31-Act`: the name and first verse, then, if the entity occurs again, a
  hyphen and the last book. Of OpenBible.info's 1274 TIPNR names, 408 equal a TIPNR name,
  700 equal exactly one once its hyphen part is dropped, and 166 equal none.

Genesis 11's ten places against the links:

| Place          | `openbible`          | `tipnr`                                | `wikidata`                      |
| -------------- | -------------------- | -------------------------------------- | ------------------------------- |
| Babylon        | two records give two | agrees                                 | agrees                          |
| Bethel         | agrees               | link gives two                         | agrees                          |
| Haran          | agrees               | agrees                                 | Q3660711 chosen, Q199547 linked |
| Negev          | agrees               | agrees                                 | none chosen, Q162843 linked     |
| Shinar         | agrees               | none chosen, `Shinar@Gen.10.10` linked | agrees                          |
| the other five | agree                | agree                                  | agree, or none for Moreh        |

## Goals / Non-Goals

**Goals:**

- A place's IDs come from the sources' links wherever they give one value.
- The agent decides a place's IDs only where the links give none, several or a wrong one,
  and the report says why.

**Non-Goals:**

- Joining people, groups or events: no field crosses sources for them.
- Pleiades, GeoNames, Wikipedia or the other `linked_data` sources.
- Choosing the `site` among OpenBible.info's candidates, which stays as it is.

## Decisions

**Follow the links from `theographic`.** Every place decision but one with only `tipnr`
or `wikipedia` has a Theographic ID, so it is the start: `openBibleUri` gives
`openbible`, and that place's `linked_data` gives `tipnr` and `wikidata`. Starting from
TIPNR was considered; no TIPNR field gives an OpenBible.info ID, only its name.

**Match a TIPNR name by its name and first verse.** A linked name matches the TIPNR name
equal to it, or else the one TIPNR name that is equal once its hyphen part is dropped.
TIPNR's own header defines that part, so this reads its format; it does not guess. A name
that matches none is no link.

**A decision overrides, and `just write` lists both kinds of difference.** Where a decision
gives a value, it is used. `just write` lists a decision equal to the linked value as
redundant, to be removed, and one that differs as an override, to be reported under
Settled. Where the links give several values, as for Babylon's two Theographic records, the
place is undecided until a decision gives one, as when sources disagree today.

**A missing link is not a conflict.** Where the links give nothing, the agent matches the
place as today.

**Shinar's TIPNR link is a judgement, not a rule.** The agent left out `tipnr` for Shinar
because TIPNR makes "Shinar" another name for Babylon. The link gives `Shinar@Gen.10.10`.
The re-import decides whether that entity is Shinar, and the report records it.

## Risks / Trade-offs

- [A linked Wikidata ID is a modern town's, not the ancient place's, as Haran's Q199547
  covers both Harran today and the ancient city, while Q3660711 is Carrhae] → The
  conventions still ask the agent to check that the item describes the ancient place, and
  to override it if not.
- [OpenBible.info names its `linked_data` sources only by key, so a key could change] →
  The keys are constants in `internal/sources`, and a test fails if Haran's links stop
  reading.
- [166 linked TIPNR names match no TIPNR entity] → No link; the agent matches as today.
