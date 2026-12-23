# Design

## Context

See proposal.md for why. Today `internal/graph` puts every note in order. `internal/notes`
already finds the first verse of a border, for `BordersOf`.

## Goals / Non-Goals

**Goals:**

- `all.EventsInOrder()` and `all.PeriodsInOrder()` return the order that today's site shows for
  the notes in `vault/`.

**Non-Goals:**

- The events of one person, group or place, which mix events and periods. They come later and
  can use the same sort.

## Decisions

**The methods return links**, as `Children` and `Members` do:

```go
func (n *Notes) EventsInOrder() []model.Link
func (n *Notes) PeriodsInOrder() []model.Link
```

**Both use one sort:**

1. By year: when it happened or started. Those with no year go last.
2. By first verse, the earliest in the Bible that the note cites. In the same year, those with
   no verse go after those with one. Only a period has no verse.
3. By file name.

**An event must have a verse.** It is in the Bible, so it has one, and the order needs it.
Every event in Theographic has verses, and a decisions file must give them for an event from
Wikipedia, so `just write` is not affected.

**Two rules of today's site are dropped**, since no note in `vault/` needs them:

- An event with no year comes right after the one it follows. Here it goes last.
- An event in the same year as the one it follows comes after it, whatever their verses. Here
  the verses decide.

## Risks / Trade-offs

- [A later chapter may have events that the dropped rules would order differently] -> the order
  of every event and period is compared once with today's site, for the notes there are now.
