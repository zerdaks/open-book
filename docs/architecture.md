# Architecture

## The pipeline

1. `just import` reads `tmp/sources`, and writes the chapter's brief into `docs/briefs`.
2. The agent reads the brief, and writes its decisions into `docs/decisions`.
3. `just check` reads the vault, decisions, briefs, maps and schemas, and writes nothing.
4. `just write` reads `tmp/sources`, the decisions, the maps and the chapter's current
   note, and writes notes into `vault`. It is unfinished: people and places come out
   empty, so don't run it on the real vault yet.
5. `just build` reads the vault, and writes the site into `site/dist`.

Solid arrows make the next thing, and dotted arrows check it:

```mermaid
flowchart TD
    A(Sources) -->|inconsistencies| B
    subgraph Y [YAML]
        B(Brief) -->|agent| C(Decisions)
        B --> D(Notes)
        C --> D
        M(Maps) --> D
    end
    D --> E(Site)

    S(Schemas) -.->|each file| Y
    P(Playground) -.->|each file| Y
    R(Rules) -.->|files together| Y

    classDef artifact fill:#f5efe0,stroke:#b59f6b,color:#4a3f1f
    classDef tool fill:#dcfce7,stroke:#22a55b,color:#14532d
    class A,B,C,D,E,M artifact
    class S,R,P tool
    style Y fill:none,stroke:#b59f6b,stroke-dasharray:5 5
```

The checks don't cover all the YAML yet: schemas check decisions and notes, the playground
only notes, and the rules everything but notes.

## The layers

| Layer           | What it does                                                                | Where it lives                         | What goes there                    |
| --------------- | --------------------------------------------------------------------------- | -------------------------------------- | ---------------------------------- |
| Inconsistencies | fix how a source writes something, before the brief is made                 | `internal/source/inconsistencies.yaml` | a source's odd verse, name or link |
| Schemas         | check the form of one decisions file or note                                | `internal/decision`, `internal/model`  | a new field, or what it can hold   |
| Playground      | compares two fields of one note, such as a birth and a death                | `validate` tags in `internal/model`    | a field that depends on another    |
| Rules           | compare decisions with each other and the briefs, and maps with the schemas | `rules`                                | a check across entries or files    |
| Maps            | say where each field of a group, event or period note comes from            | `internal/write/maps`                  | a field's source                   |

## How decisions are checked

- The schema says what an entry must always have, such as an ID.
- The rules say what it must have because the sources give it, such as an event's location.
- To leave one of those out on purpose, the agent lists the field in `leave_out`. That
  never allows a link that no source gives.
