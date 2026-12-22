---
name: code-tree
description: Outline what each command of this Go repo does, as named steps over its call tree.
argument-hint: "[fresh]"
disable-model-invocation: true
---

# Code tree

Write only to `docs/` and a scratchpad file. The scripts are in this skill's directory.

1. Run `diff.sh $ARGUMENTS`. It builds `docs/tree.yaml` from the staged code and prints the changes.
2. If it fails, show its error and stop.
3. Run `show.sh $ARGUMENTS`. It prints the old outline, or nothing on a first run.
4. Write the new outline to a scratchpad file, following the rules.
5. Run `write.sh <file> $ARGUMENTS`.
6. If it refuses, fix what it names and rerun it.
7. Say only `Outlined <changed commands>. Commit docs/ with the code.`

**Rules**

1. Keep the tree's commands in order, and each call once, in call order, its line copied unchanged.
2. Group calls into steps where they do more than one thing, under a command or a call. Name a step with a verb and its object. Split a step that does more than one thing into nested steps.
3. A command is changed when the diff adds or removes a line under it. Copy an unchanged command from the old outline as it is; drop one no longer in the tree.
4. In a changed command, keep each old step whose calls are still there, with its name, even if they moved under another call. Group the other calls by rule 2.

**Example** (`#` notes are not part of the outline)

```yaml
# tree
app/cmd/add:
  - app/cmd/add.run:
      - app/store.Load
      - app/item.Check
      - app/item.Price
      - (*app/store.Store).Save:
          - app/store.write
app/cmd/list:
  - app/store.Load
  - app/item.Sort
  - app/report.Print
```

```yaml
# outline
app/cmd/add:
  - app/cmd/add.run:                 # one call: no step
      - read the items:
          - app/store.Load
      - add the item:                # split into nested steps
          - check the item:
              - app/item.Check
          - price the item:
              - app/item.Price
      - save the items:
          - (*app/store.Store).Save:
              - app/store.write
app/cmd/list:
  - read the items:                  # steps under a command
      - app/store.Load
  - print the sorted items:
      - app/item.Sort
      - app/report.Print
```
