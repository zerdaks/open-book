# Design

## Context

See proposal.md for why. A verse holds the links in its text. `internal/bible` lists the
books in order, and `NewHome` goes through them to list the chapters.

## Goals / Non-Goals

**Goals:**

- `all.Mentions("terah-son-of-nahor")` returns `[]model.Link`, and `Person` gets:

```go
Mentions []Link `json:"mentions"` // "Genesis 11:24", "/bible/genesis/11/#v24"
```

**Non-Goals:**

- The text of each verse.
- The pages of groups and places, which will use `Mentions` too.

## Decisions

**`Mentions` returns links**, like `Siblings` and `Children`. Each has the chapter's note,
the verse and the text to show, "Genesis 11:24", made from the chapter's name.

**It goes through the Bible, not the notes**, as the home page does: the verses are then in
order, with nothing to sort and no chapter name to read, which could fail.

**One function makes a chapter's address** from its note's name: `genesis-11` becomes
`/bible/genesis/11/`. A mention adds the verse, `#v24`.

## Risks / Trade-offs

- [The vault has one chapter, so it cannot show the order across books] -> the test uses
  made-up notes from two books.
