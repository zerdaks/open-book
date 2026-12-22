# Design

## Context

See proposal.md for why. `internal/pages` returns structs ready to be written as JSON.
`internal/notes` looks up the note a link points to, and says if there is none yet.

## Goals / Non-Goals

**Goals:**

- `NewPerson(all, "abraham")` returns what the person's own note says, as on today's page.

**Non-Goals:**

- Siblings and children, which are listed eldest first and come next.
- The family tree, events and mentions.
- Wording, such as "1996 BC". The site's templates write it.

## Decisions

**A person's page is this struct:**

```go
type Person struct {
	Name         string   `json:"name"`
	OtherNames   []string `json:"otherNames"`
	Born         int      `json:"born,omitempty"` // -2126 is 2126 BC
	Died         int      `json:"died,omitempty"`
	Chronology   string   `json:"chronology,omitempty"`
	Father       *Link    `json:"father,omitempty"`
	Mother       *Link    `json:"mother,omitempty"`
	Spouses      []Link   `json:"spouses"`
	PlaceOfBirth *Link    `json:"placeOfBirth,omitempty"`
	PlaceOfDeath *Link    `json:"placeOfDeath,omitempty"`
	MemberOf     []Link   `json:"memberOf"`
	Certainty    string   `json:"certainty,omitempty"`
	Sources      []string `json:"sources"`
}

type Link struct {
	Name string `json:"name"`
	Href string `json:"href,omitempty"` // empty if it has no note yet
}
```

**`NewPerson` takes the file name, not the note.** A note does not hold its own file name,
and children will be found by it: they are the people whose father or mother it is. It
returns no error, since the names come from `all.People`.

**A link with no note gets its name from the link**, as on today's site: `hagar` becomes
"Hagar" and `birth-of-shem` becomes "Birth of Shem". The words of, in, and, the, to, son,
daughter and city stay lowercase, unless they come first.

**Empty lists are written as `[]`**, not `null`, as on the other pages.

## Risks / Trade-offs

- [No note in the vault has a mother or a group] -> the test uses made-up notes that do.
