# Design

## Context

See proposal.md for why. The code that uses the new package looks like this:

```go
all, err := decisions.Load(os.DirFS("agent/decisions"))
err = all.Check()

all.People["Abraham"].Wikidata // "Q9181"
all.Links["genesis-11"][26][1] // the words "Abram", the name "Abraham"
```

## Goals / Non-Goals

**Goals:**

- `decision` still refuses everything it refuses today.

**Non-Goals:**

- Changing `internal/write` or its copy of the schema.

## Decisions

### `decision`

**The schema takes over the validator's rules,** and the structs lose their `validate` tags:

- `maxItems: 1` for a choice that holds one value, such as `father`, and `maxItems: 0` for a date or
  `coordinate_location`, which can only be left out.
- `uniqueItems` for every other list: a `theographic_id`, `said_to_be_the_same_as`, an event's
  `verses`, a choice that holds several values, such as `spouse`, and a list of skipped verses.
- Each type gets its own `choose`, with the fields it allows. Today only the decoding refuses
  `fathr`.

**An event's `verses` are checked in Go,** since a schema cannot compare the two ends of a passage.
`Load` goes through the file's events after decoding it. `Gen.15.21-7` and `Gen.50.1-Exod.1.1` are
refused. An unknown book, such as `Gne.15.7`, is not: only `just write` refuses it.

### `decisions`

```go
type Decisions struct {
	People  map[string]decision.Person // by readable name, such as "Haran (city)"
	Places  map[string]decision.Place
	Groups  map[string]decision.Group
	Events  map[string]decision.Event
	Periods map[string]decision.Period
	Links   map[string]map[int][]decision.Link  // by chapter, then verse number
	Skips   map[string]map[string]decision.Skip // by chapter, then source ID
}
```

`Links` and `Skips` have a key for every chapter that has a file, even an empty one, so the writer can
tell a chapter that names nobody from one with no decisions.

**`Load` stops at the first problem, and names the file.** It reads the `.yaml` files directly in the
folder and ignores any other file, as `just write` does.

**A file name can be used once, across all types and chapters,** since notes cannot share a name
across folders. This also refuses one name decided twice. The error gives both names and both files.
"Haran (city)" makes `haran-city`: the name in lowercase, without apostrophes, and with a hyphen for
everything else that is not a letter from A to Z or a digit. Unlike `vault.Slug`, it has no list of
accented letters, since names are the common English ones.

**`Check` returns the first rule broken,** as `notes.Check` does, and goes through names in order so
that the error is always the same. The details of each rule:

1. The IDs are `theographic_id`, `tipnr_id`, `openbible` and `wikidata`. `site` is not one, since it
   is the ID of a place's site, not of the place. A group can share its `tipnr_id` with a place or a
   person, since only entries of one type are compared.
2. The names are compared across all types: a plain group "Haran" beside the place "Haran (city)" is
   refused.
3. The entry can be of any type and in any chapter. A link to `~` has no name to check.
4. The entry must be a place, in any chapter.
5. The IDs are those of rule 1. An ID skipped only in some verses is allowed.
6. If Abraham chooses Sarah as `spouse`, and Sarah has a choice of `spouse` without Abraham, it is
   refused. `spouse: []` is such a choice. Someone with no choice, or no entry, contradicts nobody.
   The same goes for `sibling`.

The `wikidata` part of rule 1 is new. The rest is in today's writer.

## Risks / Trade-offs

- [`decisions.schema.yaml` exists twice until the new writer replaces the old one] -> a change to one
  must be made to the other. The old copy goes with the old writer.
- [An accented letter becomes a hyphen in a file name] -> no name has one today. The odd file name
  would show in the review of the notes.
- [`Decisions` does not keep which file an entry came from] -> an error from `Check` names the
  entries, but not their files. Names are unique, so a search finds them.
