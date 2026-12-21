# Proposal

## Why

For each place, the agent matches the Theographic, OpenBible.info and TIPNR records by
verse and name, and looks up its Wikidata ID by hand. The sources already link most places
by field: Theographic's `openBibleUri` gives the OpenBible.info place (1252 of 1296
places), and OpenBible.info's `linked_data` gives the TIPNR name (1221 of 1342) and the
Wikidata ID (655). On Genesis 11's ten places, the fields agree with every OpenBible.info
and TIPNR ID the agent chose, give Negev a Wikidata ID the agent left out, and disagree on
Haran's.

## What Changes

1. **`just write` follows the links.** From a place's `theographic`, it takes `openbible`
   from `openBibleUri`; from that, `tipnr` and `wikidata` from `linked_data`. A decision's
   own value still wins.
2. **A decision gives a place's IDs only where the links fail.** The decisions file keeps
   `openbible`, `tipnr` or `wikidata` for a place only when the links give none, give
   several, as for Babylon's two Theographic records, or give the wrong one, as for Haran's
   Wikidata ID. `just write` lists a decision that repeats a linked value, and one that
   overrides it, so the report records why.
3. **The conventions say so.** `agent/conventions.md` asks the agent to check a linked
   place, not to match it, and to report each override under Settled.
4. **Genesis 11's decisions shrink.** The IDs the links already give are removed.

People, groups and events are unchanged: no field links them across sources.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change skips specs.

## Impact

- Code: `internal/write` fills a place's `openbible`, `tipnr` and `wikidata` from the
  links and lists repeats and overrides; `internal/sources` reads `openBibleUri` and the
  TIPNR and Wikidata entries of `linked_data`; `internal/brief` shows the linked IDs.
- Agent: `agent/conventions.md`, `internal/write/decisions.yaml`'s descriptions, and
  `agent/decisions/genesis-11.yaml`.
- Vault: no note changes, except Shinar's `tipnr_id` if its link is accepted; every other
  linked value equals today's or is overridden.
