# README

An Obsidian vault of linked notes on the Bible — people, places, groups, events,
periods and cross-references — beside the text it annotates, and a static reading site
that shows those annotations in context.

An agent imports one chapter at a time from open sources, and a human reviews every import
before it is committed. Each chapter goes through the same pipeline: the agent makes the
decisions, code writes the notes, and automated checks compare the result against the
sources and the project's rules.

The site is purely a layer on top of the vault: everything it says about the Bible comes
from the notes.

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

To read the notes, open `vault/` in Obsidian.

## Adding a chapter

```bash
just fetch                  # download the sources, once
just import genesis-13      # write the brief
/add-chapter genesis-13     # in Claude Code: write the decisions, then review them
just write                  # write the notes
just relations              # update docs/relations.json
just check lint test build
```

## Layout

Go code follows the common [project layout](https://github.com/golang-standards/project-layout) convention.

## Architecture

See [docs/architecture.md](docs/architecture.md).

## Licence

The code is licensed under the [MIT License](LICENSE), and the vault and `docs/` under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). See
[CREDITS.md](CREDITS.md) for the vault's sources and their licences.
