# Design

## Context

See proposal.md for why. The notes store a date as a year, negative for BC. The schemas do
not allow 0, so 0 means there is no date.

## Goals / Non-Goals

**Goals:**

- Every page words a year the same way, as today's pages do.

**Non-Goals:**

- The year function in `internal/site`, which writes today's pages from `internal/vault`.
- Labels, such as "Born in". The site's templates will write them.

## Decisions

**A year is this type** in `internal/model`:

```go
// Year is negative for BC, or 0 for no date.
type Year int

func (y Year) String() string // "1996 BC", "AD 30" or ""
```

`DateOfBirth` and `DateOfDeath` on `Person`, and `PointInTime`, `StartTime` and `EndTime` on
`Event` and `Period`, are a `Year`, and so is what the `Year` methods of `Event` and `Period`
return. Years still compare as numbers, and the notes and their schemas do not change.

**A person's page holds the text**, not the number. This replaces the earlier plan to leave
the wording to the templates. A missing date is left out of the JSON, as before.

`internal/notes` keeps printing years as numbers when dates are out of order, such as -2030,
since that is what the note says.

**Labels are written in the templates**, not read from the schemas' titles. The site is the
only thing that shows them, and reading them from the schemas would need a struct of labels
in Go for each type of page. A list of labelled facts on `Person`, in place of its separate
fields, was tried and dropped for the same reason.

## Risks / Trade-offs

- [Until the new pages replace today's, labels are in both the templates and the schemas, so
  the two could differ] -> the titles can leave the schemas once today's pages are gone.
