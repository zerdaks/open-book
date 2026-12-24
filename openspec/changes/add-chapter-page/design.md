# Design

## Context

See proposal.md for why. `Verse.Parts` splits a verse into words and links, but drops the marks of
its highlights, which this page shows.

## Goals / Non-Goals

**Goals:**

- `NewChapter` has the name, description, verses, links and highlights of today's page, but for the
  previous and next chapters.

**Non-Goals:**

- The margin.
- Changing existing code, except where the list of chapters makes it simpler.

## Decisions

**The page is `ChapterPage`, not `Chapter`.** `home.go` already has a `Chapter`, the number and
address of a chapter on the home page. Renaming that one would change existing code.

```go
type ChapterPage struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Previous    *Link       `json:"previous,omitempty"`
	Next        *Link       `json:"next,omitempty"`
	Verses      []VerseText `json:"verses"`
}

type VerseText struct {
	Number int         `json:"number"`
	Text   []VersePart `json:"text"`
}

type VersePart struct {
	Text        string `json:"text"`
	Href        string `json:"href,omitempty"` // empty if it is not a link, or has no note yet
	Highlighted bool   `json:"highlighted,omitempty"`
}
```

**A verse is cut at the `==` marks first**, and `Parts` then splits each piece as it is. Every
second piece is highlighted. A cut never goes through a link, since `Validate` refuses a mark
inside one.

**The words come from the verse, and only the address from the note.** Genesis 11:26 says
"Abram", and links to the page of Abraham. The address is the first that `linkToPerson`,
`linkToPlace`, `linkToGroup`, `linkToEvent`, `linkToPeriod` or `linkToVerse` gives. A name with no
note has none, and is only words.

**The previous and next chapters are those of the Bible.** `internal/bible` gets `Chapters`, which
lists every chapter in order. It is made once, from `Books`. `NewChapter` finds its own chapter in
the list, and takes the one before and the one after: after Genesis 50 is Exodus 1. Genesis 1 has
no previous, and Revelation 22 no next.

`ParseChapter` and `Compare` in `internal/bible`, and `Mentions` in `internal/notes`, use the list
too, and give the same results as before. `home.go` keeps its loop, as it lists the chapters under
each book.

The page then checks whether the chapter has a note. If not, it has a name but no address, like
any other link to a note that does not exist yet. Today's page has only links, and skips to the
nearest chapter in the vault.

**The description is made as today:** the name and the opening words, cut after a whole word, up
to 155 characters. `shorten` is copied from `internal/site`, which the new code does not use.

**A verse with no words has an empty list.** Some verses, such as Matthew 17:21, have a number but
no text. Astro will write today's "Not in the Berean Standard Bible's text."

## Risks / Trade-offs

- [The vault has one chapter, no link inside a highlight and no name without a note in a verse, so
  comparing with today's page does not cover these] -> the test does, with made-up chapters.
