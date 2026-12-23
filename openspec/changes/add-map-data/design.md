# Design

## Context

See proposal.md for why. Today `Places` in `internal/site` makes the list, and
`site/src/scripts/map.ts` reads it.

## Goals / Non-Goals

**Goals:**

- `mapdata.Places(all)` returns the same places as today's `places.json`.

**Non-Goals:**

- Writing the file, which a command does.
- The facts on a place's page, such as its links to its borders' verses.

## Decisions

**The structs keep the JSON names of today's `places.json`**, so `map.ts` does not change:

```go
type Place struct {
	Name        string    `json:"name"`
	Coordinates []float64 `json:"coordinate_location"`
	Href        string    `json:"href"`
	Kind        string    `json:"kind"`
	Certainty   string    `json:"certainty,omitempty"`
	VerseCount  int       `json:"verse_count,omitempty"`
	Outlines    []Outline `json:"outlines,omitempty"`
	View        View      `json:"view"`
}

type Outline struct {
	Label       string      `json:"label"`
	Style       int         `json:"style"`
	Coordinates [][]float64 `json:"coordinates"`
}

type View struct {
	Zoom   float64      `json:"zoom,omitempty"`
	Bounds [][2]float64 `json:"bounds,omitempty"` // south-west and north-east corners
}
```

**The kinds are a list in Go**, in the order of `kinds.yaml`: settlement, region, water,
landform, structure. The order matters, since a place is the first kind that lists one of its
types, or "other". A YAML file would need code to read it and an error to handle.

**`BordersOf` returns the borders themselves**, not links, since a border has no page. The
first verse a border cites is the earliest in the Bible, wherever it is in the note's list.
Borders with the same first verse come by file name.

**The rules are those of today's site:**

- A border with a place that has no coordinates is left out.
- A border's label is its `Reference`, the text of its verses with commas between.
- The view fits the outlines if there are any. Otherwise it is zoom 5 for a region and 7.3 for
  anything else.
- Places are sorted by address, not by file name: "/places/ur-city/" comes before
  "/places/ur/", but "ur" before "ur-city".

## Risks / Trade-offs

- [No border is in the vault yet, so comparing with today's `places.json` does not cover
  outlines, their order or the view that fits them] -> the tests cover them with made-up notes,
  and the old and new code are also compared once on a made-up vault with borders.
- [The kinds are in two places until the new packages replace `internal/site`] -> the list is
  short and rarely changes.
