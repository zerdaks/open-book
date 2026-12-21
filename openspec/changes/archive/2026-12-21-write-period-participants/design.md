# Design

## Context

See proposal.md for why. Today:

- `event()` in `internal/write/annotation.go` writes `participant` with `f.many` only when
  the entity is an event. For a period it writes `follows`, `verses` and dates.
- `participant` in `internal/vault/notes.yaml` is stored in events only, and derives
  `participant_in` and `events`.
- `Events()` in `internal/graph` lists the notes whose `participant` or `location` links
  to a note, and a page's Events section shows them.
- Genesis 11 has eleven periods: ten lifetimes, each with one participant, and "Sojourn in
  Canaan and Egypt", whose participants are Abraham, Sarah, Lot and Pharaoh. The decisions
  file names the first three; it does not name Pharaoh.

## Goals / Non-Goals

**Goals:**

- Every period carries the participants Theographic gives it, by field.

**Non-Goals:**

- Marking a period as someone's lifetime, or a `main_subject` (P921) link.
- Checking that a lifetime's dates, or a birth or death event's year, match its person's.
- Changing what `just check` reports beyond accepting the property.

## Decisions

**`participant`, not `main_subject`.** `participant` comes from a Theographic field and
needs nothing else. `main_subject` means "this period is X's lifetime", which no field
states: picking lifetimes would mean reading the title "Lifetime of …". Without the date
checks, nothing needs that meaning.

**The same code path as events.** A period's participants go through `f.many`, as an
event's do: a participant a decision names is linked, one it skips is left out, and one no
decision names is listed as undecided. A period gains no special case.

**Periods appear among a person's events.** `Events()` already follows `participant`, so
it lists the periods too, in the order it lists events. A separate "Periods" section was
considered and left out: it adds site code for a list that is short today.

## Risks / Trade-offs

- [Pharaoh in the Sojourn is named by no decision, so `just write genesis-11` lists him
  as undecided and exits 1] → Name Pharaoh in Genesis 11's decisions, as the conventions
  ask for an entity another refers to, with the link left unresolved until Genesis 12;
  record it in the report.
- [A person's Events section now mixes periods with events] → Accepted; each links to its
  own page, which names its type.
