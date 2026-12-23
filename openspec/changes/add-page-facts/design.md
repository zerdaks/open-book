# Design

## Context

See proposal.md for why. `model.LoadSchemas` reads the note schemas into structs, so a
property's label is at hand as, for example, `schema.Properties.DateOfBirth.Title`, "Born".
`notes.Load` uses the schemas to check the notes but does not keep them.

## Goals / Non-Goals

**Goals:**

- A template can show every fact without knowing what it is.

**Non-Goals:**

- Facts of places, groups, events and periods. They will use `Fact` too.
- Trimming the schema structs.
- The year function in `internal/site`, which writes today's pages from `internal/vault`.

## Decisions

**A fact is this struct**, and `Person` gets `Facts`:

```go
type Fact struct {
	Label string `json:"label"`           // "Born"
	Text  string `json:"text,omitempty"`  // "1996 BC"
	Note  string `json:"note,omitempty"`  // "traditional chronology"
	Links []Link `json:"links,omitempty"`
}

type Person struct {
	Name       string   `json:"name"`
	OtherNames []string `json:"otherNames"`
	Facts      []Fact   `json:"facts"`
	Mentions   []Link   `json:"mentions"`
	Sources    []string `json:"sources"`
}
```

A fact has either text or links. One link, such as a father, is a list of one.

**The order is today's page's:** Born, Died, Father, Mother, Spouse, Sibling, Children, Born
in, Died in, Member of, Certainty.

**`NewPerson` also takes the `model.PersonSchema`**, for the labels. The caller loads it with
`model.LoadSchemas`. Keeping the schemas on `Notes` would save that call, but `Notes` holds
notes.

**"Children" is written in Go**, since no note stores it. The schemas name it too, under
`x-derived` of both father and mother, but reading it there means choosing one of the two.
Siblings are worked out in part, but `sibling` is a property, so its label is its title.

**Years are worded in Go**, since a fact's text is ready to show. This replaces the earlier
plan to leave the wording to the templates. The wording is a method of a type in
`internal/model`, so every page can use it:

```go
// Year is negative for BC, or 0 for no date.
type Year int

func (y Year) String() string // "1996 BC", "AD 30" or ""
```

`DateOfBirth` and `DateOfDeath` on `Person`, and `PointInTime`, `StartTime` and `EndTime` on
`Event` and `Period`, are a `Year`, and so is what the `Year` methods of `Event` and `Period`
return. Years still compare as numbers, and the notes and their schemas do not change. A
person with no date gives a fact with no text, which is left out like any other.

`internal/notes` keeps printing years as numbers when dates are out of order, such as -2030,
since that is what the note says.

**The note is "traditional chronology"**, not "traditional", so that a template need not know
that the fact is a date. Both Born and Died have it.

**A fact with no text and no links is left out**, in one place for all facts. A person with
no facts has an empty list, written as `[]`, not `null`.

## Risks / Trade-offs

- ["Children" is in both Go and the schemas, so the two could differ] -> the comparison with
  today's pages, which take it from the schemas, covers it now.
- [No person in the vault has a mother, a group or a certainty] -> the test uses a made-up
  person who has them, with the real schemas' labels.
