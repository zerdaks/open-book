# README

An Obsidian vault of linked notes on the Bible — people, places, groups, events,
periods and cross-references — beside the text it annotates, and a static reading site
that shows those annotations in context. An agent imports one chapter at a time from
open sources, and a human reviews every import before it is committed.

## Running

To run on `macOS`:

```bash
# install the just utility
brew install just

# install dependencies
just install

# run the dev server
just run
```

## Layout

Go code follows the common [project layout](https://github.com/golang-standards/project-layout) convention.

| Path                 | Holds                                     |
| -------------------- | ----------------------------------------- |
| `vault/`             | the Obsidian vault: open it in Obsidian   |
| `site/`              | the Astro reading site                    |
| `cmd/openbook/`      | the `openbook` command                    |
| `internal/`          | Go code shared by the `openbook` command  |
| `agent/`             | import rules, schemas, decisions, reports |
| `hooks/`             | the git pre-push hook                     |
| `.claude/`           | Claude settings, hooks and skills         |
| `openspec/`          | specs and changes                         |
