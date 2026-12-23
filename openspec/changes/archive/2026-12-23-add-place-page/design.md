# Design

## Context

See proposal.md for why. `internal/notes` already has the two orders the look-ups need: the
eldest person first, and the earliest event first. It also has `BordersOf` and `Mentions`.

## Goals / Non-Goals

**Goals:**

- `NewPlace(all, "haran-city")` has the facts that today's page shows, in the same order, but for
  the one listed below, and all its types.

**Non-Goals:**

- The words of the verse beside each mention. The pages of people and groups do not have them yet
  either.

## Decisions

**Four look-ups return links**, as `Members` does:

```go
func (n *Notes) PlacesIn(place string) []model.Link
func (n *Notes) BornIn(place string) []model.Link
func (n *Notes) DiedIn(place string) []model.Link
func (n *Notes) EventsAt(place string) []model.Link
```

**`EventsAt` is not part of `EventsOf`.** `EventsOf` finds the events someone took part in, by
`participant`, and `EventsAt` those that happened somewhere, by `location`.

**`Place` has what the page shows:**

```go
type Place struct {
	Name                 string
	OtherNames           []string
	Types                []string
	LocatedIn            *Link
	PlacesIn             []Link
	SaidToBeTheSameAs    []Link
	BornHere             []Link
	DiedHere             []Link
	Borders              []Link
	Coordinates          []float64
	CoordinateConfidence int
	Certainty            string
	Events               []Link
	Mentions             []Link
	Sources              []string
}
```

- The JSON names are in snake case, and the coordinates are `coordinate_location`, as in the
  notes and the map data.
- The lists are `[]` when empty. `LocatedIn`, `Coordinates`, `CoordinateConfidence` and
  `Certainty` are left out when the note does not have them.
- A border has no page, so its link has the name of its verses, such as "Genesis 10:19–20", and
  goes to the first verse it lists, as today.
- There are no periods, since a period has no location.

**`Types` are the note's `place_type`, all of them, as written.** Today's page picks one, so Ur
is a "settlement" there and a "region" and "settlement" here. They are not the map data's
`kind`, which groups types: a river is "water" there, and "river" here.

## Risks / Trade-offs

- [No place in the vault has a border, is inside another or has one inside it, so comparing with
  today's pages does not cover these] -> the tests have made-up places that do.
