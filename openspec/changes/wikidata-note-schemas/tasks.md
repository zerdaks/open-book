# Tasks

## 1. The schemas

- [x] 1.1 Add `internal/vault/common.schema.yaml` with the value types of the design (`item`, `items`, `time`, `globe-coordinate`, `string`, `strings`, `item-id`), each with a `description`; verify with a test that compiles it with `santhosh-tekuri/jsonschema/v6` and checks one passing and one failing value per type, including `globe-coordinate: []` and a year and coordinates as yaml/v3 decodes them
- [x] 1.2 Add `chapter`, `person`, `place`, `group`, `event`, `period` and `border` `.schema.yaml` files, draft 2020-12, each with `additionalProperties: false`, its `required` list, `instance_of` as a `const` of its type (none for chapter), and every property `notes.yaml` stores in that type with its `description`, `x-wikidata` and `x-derived`; verify with a test that every schema compiles, that a property has the same definition in every schema that has it, that each `x-wikidata` is `P` and digits, and that no derived name is a property
- [x] 1.3 Allow `github.com/santhosh-tekuri/jsonschema/v6` in the `vault` depguard rule of `.golangci.yml`; verify with `just lint`

## 2. The check reads the schemas

- [ ] 2.1 Replace the `notes.yaml` loader in `internal/vault/schema.go` with one that embeds and compiles the schemas once, and derives `Stores`, `IsDate` and the derived names, in file order, from them; verify with `schema_test.go` rewritten for the schemas: `Stores("person", "father")`, `IsDate("start_time")`, not `IsDate("father")`, and "father and mother" for `children`
- [ ] 2.2 Replace `checkProperties` and `checkValues` with `checkSchema`, which validates a note's front matter against its folder's schema and reports each failing property as `"<property>": <message>`, with today's message for a stored derived name; verify with `check_test.go`'s cases for unknown, misplaced, derived, missing and wrongly formed properties and a wrong `instance_of`, updated to the new messages
- [ ] 2.3 Delete `internal/vault/notes.yaml`, `valueKinds`, `forms` and the code only they used; verify with `just lint` and `just test`

## 3. References

- [ ] 3.1 Point the references to `notes.yaml` at the schemas: `agent/conventions.md`, the comments in `internal/write/annotation.go` and `internal/brief/render.go`, the description in `internal/write/decisions.yaml`, and the `tagliatelle` exclusions in `.golangci.yml`, dropping the one for `internal/vault/schema.go` if no struct tag needs it; verify that `grep -r notes.yaml` finds it only in archived changes and `just lint` passes

## 4. The vault passes

- [ ] 4.1 Run `just check` on the real vault and `just write genesis-11`: no problem is reported and no note changes; verify with `git status`
