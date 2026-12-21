# Proposal

## Why

Nothing links "Lifetime of Abraham" to Abraham except its name. Theographic links them by
field: the lifetime's `participants` lists Abraham, as every one of its 27 lifetimes lists
its own person. `just write` reads `participants` only for events, so a period's are
dropped.

## What Changes

1. **Periods get participants.** `just write` writes a period's Theographic
   `participants` as `participant` (P710), as it does for an event. "Lifetime of Abraham"
   gets `participant: ["[[abraham]]"]`; "Sojourn in Canaan and Egypt" gets Abraham,
   Sarah, Lot and Pharaoh. No title is read: whether a period is a lifetime stays
   unstated.
2. **`participant` is allowed on periods.** `internal/vault/notes.yaml` stores it in
   periods as well as events, so `just check` accepts it.
3. **Pages show it.** A period's page lists its participants, and a person's page lists
   the periods they take part in under Events, as it does their events. Abraham's page
   lists "Lifetime of Abraham" and "Sojourn in Canaan and Egypt".

Both sets of dates stay as they are, and `just check` gains no date warnings.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The change skips specs.

## Impact

- Code: `internal/write` writes `participant` for periods; `internal/vault/notes.yaml`
  stores it in periods.
- Vault: `just write genesis-11` adds participants to its eleven periods.
- Site: no code change; period and person pages show the new links.
