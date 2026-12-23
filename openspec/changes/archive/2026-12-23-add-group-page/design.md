# Design

## Context

See proposal.md for why. A person's note stores the groups they are a member of, and a
group's note the group it is part of. No note stores a group's members or subgroups.

## Goals / Non-Goals

**Goals:**

- `NewGroup(all, "chaldeans")` returns what today's page shows, without the events.

**Non-Goals:**

- Events.
- Checking that `member_of` and `part_of` link to a group.

## Decisions

**A group's page is this struct**, in the order of today's page:

```go
type Group struct {
	Name       string   `json:"name"`
	OtherNames []string `json:"otherNames"`
	Members    []Link   `json:"members"`
	PartOf     *Link    `json:"partOf,omitempty"`
	Subgroups  []Link   `json:"subgroups"`
	Certainty  string   `json:"certainty,omitempty"`
	Mentions   []Link   `json:"mentions"`
	Sources    []string `json:"sources"`
}
```

**`NewGroup` takes the file name**, like `NewPerson`, since members and subgroups are found
by it. Its links and empty lists work as on the person page.

**`Members` and `Subgroups` are methods of `Notes`**, like `Children`, and work the same way:
they go through every person, or every group, and keep those that name the group.

**Members are listed eldest first**, in the order that siblings and children share.

**Subgroups are listed by file name**, as today, since a group has no date.

**Both look only one step away**, as today: a member of a subgroup is not listed as a member
of the larger group.

## Risks / Trade-offs

- [The vault has one group, with no members, and it is part of no other] -> the tests use
  made-up notes.
