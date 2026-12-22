# Design

## Context

See proposal.md for why. `internal/pages` has `NewHome`, which returns a struct ready to be
written as JSON. The schemas require every note to have a name, and a verse count to be at
least 1.

## Goals / Non-Goals

**Goals:**

- `NewPeople(all)`, `NewPlaces(all)` and `NewGroups(all)` return what each list shows, in
  the order of today's site.

**Non-Goals:**

- The lists of events and periods, which need the order of events.
- Wording, such as "Most named first". The site's templates write it.

## Decisions

**A list is this struct:**

```go
type List struct {
	Entries []Entry `json:"entries"`
}

type Entry struct {
	Name   string `json:"name"`
	Href   string `json:"href"`             // "/people/abraham/"
	Verses int    `json:"verses,omitempty"` // how many verses name it
}
```

**All three share one order**: most verses first, then by name ignoring capitals, then by
link. An entry without a count has 0, so it comes last, and groups, which have no counts,
come by name. The link settles two entries with the same name: Go goes through a map in a
random order, so without it the list could change between runs.

**No entries is an empty list**, so that JSON has `[]` and not `null`, as on the home page.

## Risks / Trade-offs

- [Every person and place in the vault has a count] -> the test uses made-up notes, one
  without a count.
