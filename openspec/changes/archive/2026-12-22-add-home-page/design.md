# Design

## Context

See proposal.md for why. `internal/notes` loads the vault, and `internal/bible` lists the
books in order.

## Goals / Non-Goals

**Goals:**

- `NewHome(all *notes.Notes) Home` returns what the home page shows, ready to be written as
  JSON.

**Non-Goals:**

- Writing the JSON file, or changing the site.
- The other pages.
- Wording, such as "1 person" or "No chapters have been imported yet". The site's templates
  write it.

## Decisions

**The home page is this struct:**

```go
type Home struct {
	Books  []Book `json:"books"`
	Counts Counts `json:"counts"`
}

type Book struct {
	Name     string    `json:"name"`
	Chapters []Chapter `json:"chapters"`
}

type Chapter struct {
	Number int    `json:"number"`
	Href   string `json:"href"` // "/bible/genesis/11/"
}

type Counts struct {
	People  int `json:"people"`
	Places  int `json:"places"`
	Groups  int `json:"groups"`
	Events  int `json:"events"`
	Periods int `json:"periods"`
}
```

**It goes through the Bible, not the notes.** For each chapter of each book in
`bible.Books`, it looks for a note. The chapters are then in order and grouped by book, with
nothing to sort. Going through the notes instead means reading each name, which can fail,
then sorting and grouping.

**No books is an empty list.** Go writes a nil list as `null`, which a template cannot go
through, so `Books` starts as an empty list and is written as `[]`.

**`internal/pages` uses only the new packages**: `notes`, `model` and `bible`. A lint rule
keeps it so.

## Risks / Trade-offs

- [The vault has one chapter, so it cannot show that the order is right] -> the test uses
  made-up notes from two books.
