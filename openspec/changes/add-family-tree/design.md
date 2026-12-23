# Design

## Context

See proposal.md for why. `internal/notes` already finds a person's children, eldest first.
`Check` returns the first rule that the notes break between them, and has no rule about
loops: a note can name its own person as father.

## Goals / Non-Goals

**Goals:**

- `all.FamilyTree("terah-son-of-nahor")` returns the tree that today's page shows.

**Non-Goals:**

- Folding a long tree, which the site's script does.
- Showing that someone is listed twice, which today's page does not do either.

## Decisions

**The tree is a method of `Notes`**, beside `Children`, which it uses. A package of its own
would have to be given the people and `Children`, both from `Notes`.

**Descendants are nested**, not a flat list with a depth, since that is the shape of a
family and the site's templates can lay it out directly:

```go
type FamilyTree struct {
	Ancestors   []model.Link // earliest first
	Descendants []Descendant
}

type Descendant struct {
	Person   model.Link
	Children []Descendant
}
```

**The rules are those of today's site:**

- The line of ancestors goes through the father, or the mother where there is no father.
- An ancestor with no note yet is listed, and the line stops there.
- Children come eldest first, each with their own children below.
- Someone reached twice, such as through both parents, is listed both times, with their
  children only the first time.

The person is in neither list. The site's templates have their name.

**`Check` refuses loops, not `FamilyTree`.** Someone who is their own ancestor is a mistake
in the notes, as is a link to the wrong type of note. `Check` goes up from everyone through
both father and mother, so it finds loops that a tree's one line would miss, and its error
names the person. `FamilyTree` then needs no guard, and neither it nor `NewPerson` returns an
error. Someone reached through both parents is not a loop.

**A person's page has its own tree**, with names and addresses in place of links:

```go
type FamilyTree struct {
	Ancestors   []Link       `json:"ancestors"`
	Descendants []Descendant `json:"descendants"`
}

type Descendant struct {
	Link

	Children []Descendant `json:"children"`
}
```

`Person` has it as `FamilyTree`, `familyTree` in JSON. Every list is written as `[]` when
empty, at each level, as on the other pages.

## Risks / Trade-offs

- [`FamilyTree` never finishes on notes with a loop] -> its comment says that the notes must
  have passed `Check`.
- [No note in the vault has a mother, so no one is reached twice] -> the tests use made-up
  people.
