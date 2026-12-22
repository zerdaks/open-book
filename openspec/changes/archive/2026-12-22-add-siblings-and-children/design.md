# Design

## Context

See proposal.md for why. A person's note stores their siblings, father and mother, but not
their children. `internal/pages` turns links into what a page shows with `links`.

## Goals / Non-Goals

**Goals:**

- `all.Siblings("abraham")` and `all.Children("abraham")` return `[]model.Link`, in the
  order of today's site.

**Non-Goals:**

- The family tree, events and mentions.

## Decisions

**They are methods of `Notes`**, since both are about how notes relate, not about a page.
They return links, like those on the notes, so `internal/pages` shows them the way it shows
spouses.

**Children are found by going through everyone** and keeping those whose father or mother is
that person. An index would be quicker, but has to be built and kept, and the vault is small.

**Both share one order:**

1. people with a date of birth, eldest first;
2. people with a note but no date of birth;
3. people with no note yet.

If two are level, the file name decides. A date of birth of 0 means there is none, so it is
checked before the years are compared: otherwise someone born in AD 30 would come after
people with no date.

**`Siblings` sorts a copy**, so the note keeps its own order.

**No guard against loops is needed**: both look only one step away.

## Risks / Trade-offs

- [No note in the vault has a mother or an AD date of birth] -> the test uses made-up notes
  that do.
