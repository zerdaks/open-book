# Design

## Context

See proposal.md for why. `EventsInOrder` and `PeriodsInOrder` already give the order that the
timelines need, and `When` the dates.

## Goals / Non-Goals

**Goals:**

- `NewEvent` and `NewPeriod` have the facts, names, links and order of today's pages, for the
  notes in `vault/`.

**Non-Goals:**

- The verses that mention an event or a period. No verse in `vault/` links to one.

## Decisions

**Four look-ups return links, earliest first:**

```go
func (n *Notes) PartsOf(event string) []model.Link
func (n *Notes) EventsFollowing(event string) []model.Link
func (n *Notes) PeriodsFollowing(period string) []model.Link
func (n *Notes) EventsIn(period string) []model.Link
```

**The pages have what today's show:**

```go
type Event struct {
	Name         string
	OtherNames   []string
	When         string // "1921 BC"
	Chronology   string
	Participants []Link
	Locations    []Link
	Period       *Link
	PartOf       *Link
	Parts        []Link
	Follows      *Link
	FollowedBy   []Link
	Verses       []Link
	Before       []DatedEntry // up to three
	After        []DatedEntry // up to three
	Certainty    string
	Sources      []string
}

type Period struct {
	Name         string
	OtherNames   []string
	When         string // "2126 BC to 1921 BC"
	Chronology   string
	Participants []Link
	Follows      *Link
	FollowedBy   []Link
	Events       []Link
	Before       []DatedEntry
	After        []DatedEntry
	Certainty    string
	Sources      []string
}
```

The JSON names are in snake case. The lists are `[]` when empty, and the rest is left out when
the note does not have it.

**The timeline is two lists**, earliest first, and the page puts itself between them. An event
has the events around it, and a period the periods. The first has an empty `Before`, and the last
an empty `After`.

**`linkToParticipant` links to a person or a group.** A participant can be either, and their
addresses differ. One with no note, such as "Pharaoh Time of Abraham", is only a name, and
nothing says which it is, so they cannot be two lists.

**A verse links to its chapter only if the chapter is in the vault.** Otherwise it is only text,
as today. The verses of an event and of a border both do this. The mentions do not need it, since
they come from the chapters.

**Each verse of a border is its own link**, so that each can be opened. Today's page has one link
for all of them, such as "Genesis 10:19–20, Genesis 15:18", which goes to the first.

## Risks / Trade-offs

- [In `vault/`, no event is part of another, no period follows another, no group is a participant
  and there are no borders, so comparing with today's pages does not cover these] -> the tests
  do, with made-up notes.
