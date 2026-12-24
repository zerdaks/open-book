# Design

## Context

See proposal.md for why. A verse keeps its text as written, such as
`he became the father of [[terah-son-of-nahor|Terah]].`, and `Mentions` returns only links.

## Goals / Non-Goals

**Goals:**

- Each mention has the same link, text and bold names as today's pages.

**Non-Goals:**

- The chapter page.
- Highlights in a mention. Today's pages do not show them there.
- Links to the other people, places and groups in the verse. Today they are plain text there.

## Decisions

**`Parts` returns the verse in order, each part plain text or a link:**

```go
type Part struct {
	Text string // as shown, such as "Terah"
	Link *Link  // nil if plain text
}

func (v Verse) Parts() []Part
```

It returns data, where `Replace` returned one string, so that Astro writes the HTML. It leaves
out empty parts, such as the one before a link that starts the verse.

**`Mentions` returns the verse, not its parts**, so `internal/notes` does not decide how a verse
is shown:

```go
type Mention struct {
	Link  model.Link // "Genesis 11:24"
	Verse model.Verse
}
```

A verse that names the note twice is still one mention.

**The pages mark the name by its link, not its words.** "Abram" is marked on the page of Abraham,
and every time the verse links to him:

```go
type Mention struct {
	Verse Link          `json:"verse"`
	Text  []MentionPart `json:"text"`
}

type MentionPart struct {
	Text  string `json:"text"`
	Named bool   `json:"named,omitempty"` // names the page's person, place or group
}
```

One function makes the mentions of all three pages, and replaces `linksToVerses`. The list is
`[]` when empty.

## Risks / Trade-offs

- [The chapter page shows highlights, and `Parts` drops their marks] -> that change adds to
  `Part` whether it is highlighted, and splits the text at the marks too. Mentions can ignore it.
- [The only highlighted verse in `vault/`, Genesis 11:4, names nobody, so comparing with today's
  pages does not cover highlights] -> the test of `Parts` does.
