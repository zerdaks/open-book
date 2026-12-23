# Design

## Context

See proposal.md for why. `EventsInOrder` and `PeriodsInOrder` in `internal/notes` already give
the order. Today's lists look like this:

```text
20th century BC
  1996 BC   Birth of Abraham
  1978 BC   Death of Reu
19th century BC
  1878 BC   Death of Salah
```

## Goals / Non-Goals

**Goals:**

- `NewEvents(all)` and `NewPeriods(all)` have the headings, dates, names, links and order of
  today's pages, for the notes in `vault/`.

**Non-Goals:**

- The line "Traditional chronology" at the top of both pages. It is the same fixed text on each,
  so the page holds it, as it holds the labels.

## Decisions

**The model has what needs only one year or note:**

```go
func (y Year) Century() string  // "20th century BC"
func (e Event) When() string    // "1996 BC"
func (p Period) When() string   // "2126 BC to 1921 BC"
```

All three return "" for no date, as `Year.String` does. 2000 BC is in the 20th century BC and
2001 BC in the 21st, AD 100 in the 1st century AD and AD 101 in the 2nd, as today.

**Both lists have the same struct:**

```go
type DatedList struct {
	Centuries []Century `json:"centuries"`
}

type Century struct {
	Name    string       `json:"name"` // "20th century BC", or "Undated"
	Entries []DatedEntry `json:"entries"`
}

type DatedEntry struct {
	Name string `json:"name"`
	Href string `json:"href"`
	When string `json:"when,omitempty"` // "1996 BC"
}
```

- A period is under the century it starts in, as today.
- Those with no date are last, under "Undated", which the list writes. They have no `When`.
- `Centuries` is `[]` when there are no notes.

**An event that is part of a bigger one is listed by its own date.** Today's page puts it under
the bigger one. No event in `vault/` is part of another, so this rule is dropped.

## Risks / Trade-offs

- [No note in `vault/` is undated or in AD, so comparing with today's pages does not cover
  these] -> the tests do.
