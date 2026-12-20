# Design

## Context

See proposal.md for why. `cmd/site` writes every page as Markdown with front matter
(`internal/site`), and Astro draws it with three layouts. The Markdown processor is
Sätteri (`@astrojs/markdown-satteri`), set up in `site/astro.config.mjs`.

## Goals / Non-Goals

**Goals:**

- No page works out its verse IDs or its type.
- The events and periods lists come in their final order, under their final headings.

**Non-Goals:**

- Replacing the `<mark>` HTML around highlights. Sätteri's attributes cannot mark an
  arbitrary stretch of words.
- Writing the A–Z order of lists in the build.

## Decisions

### Verse IDs

**Attributes, not HTML.** Sätteri's `features.attributes` reads `{#id}` at the end of a
paragraph as that paragraph's ID. Tried with the installed version:

```
**12** And as people journeyed to [Shinar](/places/shinar/). {#v12}
```

gives `<p id="v12"><strong>12</strong> And as people journeyed to <a …>Shinar</a>.</p>`.
The ID is on the whole verse, as the script gives it today.

- `site.go` writes ` {#vN}` after each numbered verse's text. A verse without a number
  gets no ID, as today.
- `astro.config.mjs` passes `features: { attributes: true }` to `satteri`.
- With attributes on, a `{` in any page's text could start an attribute. `escape` adds
  `{` and `}` to `markdownSpecial`, so text never does.
- `verses.ts`, `lib/verse.ts` and its test go, with the import in `Chapter.astro`.

Rejected: inline HTML such as `<strong id="v12">`, since pages stay plain Markdown; a
Markdown plugin in `astro.config.mjs`, since the site would still work the ID out.

### Page type

`entry.go` and `lists.go` add a `type` field to the front matter, the note's folder,
such as `"places"`. `Entry.astro` and `List.astro` read `frontmatter.type` and stop
reading `Astro.url`. `Entry.astro` still finds its section's label in
`annotationTypes`, which the chapter toggles need anyway.

### Undated events

`years()` goes. `order()` places notes in three steps:

1. Dated notes, by year, then first verse, then name, as today.
2. After each placed note, the undated notes that follow it, by first verse then name,
   each followed in turn by its own undated followers.
3. The undated notes still unplaced, which follow nothing dated, by first verse then
   name, each followed by its undated followers. A loop of `follows` links is placed at
   its member with the earliest verse, then name.

`Graph.Year` returns only a note's own year, so `century()` files every undated note
under "Undated". The "Undated" heading comes last because step 3 does.

`Graph.Year`'s only caller is `century()`; `vault/check.go` reads `Note.Year` and is not
affected.

## Risks / Trade-offs

- Attributes are on for every page, not only chapters. Escaping `{` and `}` keeps text
  from being read as one; a list or entry page that relied on a literal `{` still shows
  it.
