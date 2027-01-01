# Architecture

## The pipeline

```mermaid
flowchart TD
    O(Online sources) ==>|just fetch| A(Sources<br/>tmp/sources)
    A ==>|just import| B(One brief per chapter<br/>docs/briefs)
    B ==>|"agent: /add-chapter"| C(Decisions<br/>docs/decisions)
    W(Wikidata) ==>|"agent: /add-chapter"| C
    C ==>|just write| D(Notes<br/>vault)
    B ==>|just write| D
    D ==>|"agent: /add-borders"| D
    O ==>|just fetch-work| K(Works<br/>tmp/works)
    K ==>|"agent: /add-claim"| D
    W ==>|"agent: /add-claim"| D
    D ==>|just relations| F(Relations<br/>docs/relations.json)
    F ==>|just build| E
    D ==>|just build| E(Site<br/>site/dist)

    I(Inconsistencies) -->|just import| B
    M(Field mappings) -->|just write| D
    H(Highlights<br/>docs/highlights.yaml) -->|just write| D

    classDef artifact fill:#f5efe0,stroke:#b59f6b,color:#4a3f1f
    classDef input fill:#dbeafe,stroke:#3b82f6,color:#1e3a8a
    class O,W,A,B,C,D,E,F,K artifact
    class I,M,H input
```

Each chapter has one brief. The agent makes its decisions from it, the rules check them
against it, and `just write` makes the notes from it, so all three work from the same data.

The site is purely a layer on top of the vault: everything it says about the Bible comes
from the notes, either directly or through `docs/relations.json`, which is built from them.

## The layers

| Layer                   | Where it lives                                               | What it does                                           |
| ----------------------- | ------------------------------------------------------------ | ------------------------------------------------------ |
| Inconsistencies         | `internal/source/inconsistencies.yaml`                       | corrects names, verse numbers and links in the sources |
| JSON Schema             | `internal/decision`, `internal/highlights`, `internal/model` | checks the form of decisions, highlights and notes     |
| go-playground/validator | `validate` tags in `internal/highlights`, `internal/model`   | checks that the fields in a note or highlights agree   |
| OPA rules               | `rules`                                                      | checks that files agree with each other                |
| OPA relations           | `relations`                                                  | works out what the notes don't say themselves          |
| Field mappings          | `internal/write/mappings`                                    | says where a note's values come from                   |

## Derived fields

A derived field is a value that no source gives as it is, so our code works it out. For
example, a person's `verse_count` is the number of verses that Theographic lists for them.
Their purpose is to support the mappings, which have only paths and simple filters.

- They live in the sources or the brief packages.
- They are super simple. If one isn't, the agent decides it.
- They can't easily be done in a mapping.

## Validation

```mermaid
flowchart TD
    S(Single-file validation<br/>JSON Schema and<br/>go-playground/<br/>validator) -.->|just check| D(Notes)
    S -.->|just check| C(Decisions)
    R(Cross-file validation<br/>OPA rules) -.->|just check| C
    R -.->|just check| D
    B(One brief per chapter) -->|used by| R
    R -.->|just check| M(Field mappings)

    classDef artifact fill:#f5efe0,stroke:#b59f6b,color:#4a3f1f
    classDef input fill:#dbeafe,stroke:#3b82f6,color:#1e3a8a
    classDef tool fill:#dcfce7,stroke:#22a55b,color:#14532d
    class B,C,D artifact
    class M input
    class S,R tool
```

| File                                                        | Written by       | Validated by                                    |
| ----------------------------------------------------------- | ---------------- | ----------------------------------------------- |
| `docs/briefs/*.yaml`                                        | `just import`    | Go struct, OPA rules                            |
| `docs/decisions/*.yaml`                                     | `/add-chapter`   | JSON Schema, Go struct, OPA rules               |
| `docs/highlights.yaml`                                      | by hand          | JSON Schema, Go struct, go-playground/validator |
| `docs/chapters.md`                                          | `/add-chapter`   | -                                               |
| `docs/borders.md`                                           | `/add-borders`   | -                                               |
| `docs/claims.md`                                            | `/add-claim`     | -                                               |
| `vault/borders/*.md`                                        | `/add-borders`   | JSON Schema, Go struct, OPA rules               |
| `vault/{bible,people,places,groups,events,periods}/**/*.md` | `just write`     | JSON Schema, Go struct, go-playground/validator, OPA rules |
| `vault/{works,claims}/*.md`                                 | `/add-claim`     | JSON Schema, Go struct, OPA rules               |
| `docs/relations.json`                                       | `just relations` | Go struct, OPA rules                            |
| `internal/write/mappings/*.yaml`                            | by hand          | Go map, OPA rules                               |
| `internal/source/inconsistencies.yaml`                      | by hand          | Go struct                                       |
| `site/src/data/**/*.json`                                   | `just build`     | Go struct                                       |
| `site/public/places.json`                                   | `just build`     | Go struct                                       |

- Single-file validation checks what a file must always have, such as an ID, and that its
  fields agree, such as a birth before a death.
- Cross-file validation checks a file against the others, such as the links in the
  decisions, like an event's location, against what the sources give:
  - A link the sources give must be there, unless its field is in `leave_out`.
  - A link that TIPNR marks with `?` must also be in `uncertain`, where the agent can list
    others it doubts.
  - If a verse links a word, every use of that word in the verse must be linked, or marked
    `~`.
  - A link that no source gives is never allowed.
