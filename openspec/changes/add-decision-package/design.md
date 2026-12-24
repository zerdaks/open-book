# Design

## Context

See proposal.md for why. `internal/write` embeds `decisions.schema.yaml` and reads decisions into
its own private structs. The schema refers to four value types in
`internal/model/common.schema.yaml`: `theographic-id`, `tipnr-id`, `item-id` and `certainty`.

The code that uses the new package looks like this:

```go
schema, err := decision.LoadSchema()
decisions, err := decision.Load(schema, data)

decisions.People["Abraham"].Wikidata // "Q9181"
decisions.Links[26][1]               // the words "Abram", the name "Abraham"
```

## Goals / Non-Goals

**Goals:**

- A decisions file that breaks its schema is refused, and one that passes loses nothing in the
  structs.
- `internal/decision` uses nothing else in the repo.

**Non-Goals:**

- Changing existing code.
- Rules that compare entries or files.
- Reading the `agent/decisions` folder, or checking a file's name.

## Decisions

**The schema is copied, with its four value types.** Go can only embed files from a package's own
folder, and `internal/write` keeps its file. The copy differs from it in four ways:

- `theographic-id`, `tipnr-id` and `item-id` are copied from `common.schema.yaml` into its `$defs`,
  and the references point to them there.
- `certainty` is already the name of a definition in the schema, which only refers to the shared
  one. It takes the shared one's description and values in place of the reference.
- A link's name needs at least one character (`minLength: 1`), so `Abram: ""` is refused. Only a
  name or `~` is allowed.
- The comment at the top no longer says that the value types are in `common.schema.yaml`.

**`go-playground/validator` checks what the schema does not,** on the structs, as in
`internal/model`. No rule compares two entries:

- A property that holds one value, such as `father`, takes at most one choice. A date or
  `coordinate_location` takes only `[]`.
- No value is repeated in a list: a `theographic_id`, `said_to_be_the_same_as`, an event's `verses`,
  a `choose` list or a list of skipped verses. A verse's links may repeat.

**The file is checked, then decoded,** as `model.LoadNote` does. Decoding refuses unknown keys. An
empty file is allowed, as the schema's comment says, and is checked as a file with no sections.

**Verse numbers are read as text for the check.** YAML reads the `4` of `links: {4: ...}` as a
number, and the schema checker refuses a map whose keys are not text. So for the check, `links` is
decoded into a map with text keys, which keeps each number as it is written. The structs then hold
it as an `int`. Only `links` needs this: the keys of every other section are names or IDs.

**One flat struct per type of entry,** as in `internal/model`, with the schema's fields in its
order. Four values need more than a plain type:

```go
type Decisions struct {
	People  map[string]Person `yaml:"people"`
	Places  map[string]Place  `yaml:"places"`
	Groups  map[string]Group  `yaml:"groups"`
	Events  map[string]Event  `yaml:"events"`
	Periods map[string]Period `yaml:"periods"`
	Links   map[int][]Link    `yaml:"links"` // by verse number
	Skip    map[string]Skip   `yaml:"skip"`  // by source ID
}

// OneOrMore is written as one value or a list: a theographic_id, or an event's verses.
type OneOrMore []string

// Link is written "Abram: Abraham".
type Link struct {
	Words string
	Name  string // empty for ~, which leaves the words plain
}

// Skip is written "everywhere" or as a list of verses.
type Skip struct {
	Everywhere bool
	Verses     []int
}
```

The fourth is `choose`, a struct per type, such as `PersonChoice`, with a list for each property
that today's writer lets that type choose. Decoding refuses any other, such as `fathr`. `spouse: []`
leaves the property out of the note, so it loads as an empty list, which differs from no `spouse` at
all. A `map[string][]string` would be shorter, but its tags cannot give each property its own limit.

`Name` is a plain `string`, empty for `~`. The schema refuses `""`, so an empty `Name` always means
`~`.

## Risks / Trade-offs

- [`decisions.schema.yaml` exists twice until the new writer replaces the old one] -> a change to
  one must be made to the other. The old copy goes with the old writer.
- [The four value types stay in both `common.schema.yaml` and the new schema] -> a change to one
  must be made to the other.
- [`internal/model` has code that compiles a schema and decodes strictly] -> `internal/decision`
  has its own few lines of each.
