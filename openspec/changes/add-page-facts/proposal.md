# Proposal

## Why

`Person` in `internal/pages` has a field for each thing a person's page lists, from `Born` to
`Certainty`, and none of them has a label. The site's templates would have to know every
field, its label and its place in the order, and do so again for places, groups, events and
periods.

## What Changes

- `internal/pages` gets `Fact`, a labelled row of a page, such as "Born: 1996 BC, traditional
  chronology" or "Father: Terah (son of Nahor)".
- `Person` gets one list of facts, in the order of today's page, instead of the fields from
  `Born` to `Certainty`. A fact with nothing in it is left out.
- A property's label is its title in the note schemas, as on today's page.
- `internal/model` gets `Year`, a year that words itself, such as "1996 BC". Every date on a
  person, event or period is one.

Names, mentions and sources stay as they are.

No command uses `internal/pages` yet, so the site does not change.

## Capabilities

### New Capabilities

None. The change skips specs.

### Modified Capabilities

None.

## Impact

- Code: `internal/model`, `internal/notes`, which compares years, and `internal/pages`.
- Dependencies: none new.
