# Proposal

## Why

The pages that list every event and every period do not exist in `internal/pages` yet.

## What Changes

- `internal/model` gets the century of a year, such as "20th century BC", and the dates of an
  event or a period, such as "1996 BC" or "2126 BC to 1921 BC". The pages of events and periods
  will need the dates too.
- `internal/pages` gets `NewEvents` and `NewPeriods`, which list every event and every period
  under a heading for each century, earliest first.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/model` and `internal/pages`.
- Dependencies: none new.
