# Design

## Context

See proposal.md for why. `internal/notes` already has the sort that puts events and periods in
order, for `EventsInOrder` and `PeriodsInOrder`.

## Goals / Non-Goals

**Goals:**

- `NewPerson(all, "abraham")` has the events and the periods that today's page lists, each in
  the same order.

**Non-Goals:**

- The events of a place, which come with its page.

## Decisions

**Events and periods are two lists**, so that each holds what its name says. Today's page mixes
them in one list called "Events".

**`EventsOf` and `PeriodsOf` return links**, as `Children` and `Members` do:

```go
func (n *Notes) EventsOf(note string) []model.Link
func (n *Notes) PeriodsOf(note string) []model.Link
```

**Events and periods are sorted separately**: events by year, first verse and file name, periods
by year and file name. They are never in one list, so the rule that put a note with no verse
after those with one, in the same year, is removed.

**To take part is to be a `participant`** of the event or period. An event's `location` does not
count, since it is a place.

**`linkToEvent` and `linkToPeriod` make the links**, such as "/events/birth-of-abraham/" and
"/periods/lifetime-of-abraham/".

`Events` and `Periods` are `events` and `periods` in JSON, and `[]` when empty, as the other
lists are.

## Risks / Trade-offs

- [The only group in the vault, the Chaldeans, has no events or periods, so comparing with
  today's page does not cover a group with some] -> the test of `Group` has a made-up group that
  took part in an event and a period.
