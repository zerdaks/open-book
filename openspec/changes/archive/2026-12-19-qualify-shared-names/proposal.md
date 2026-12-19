# Proposal

## Why

A shared name is found out late. When a second Aphek arrives in a later chapter, the
first Aphek's note is renamed, and every note and decisions file that names it has to
follow. Renames exist only because of that, and they make every other writer of the
vault, such as the border notes `add-map-layer` plans, keep up with them.

The sources already list every person and place in the Bible, so a name's clash is
known on its first import.

Test case: Genesis 11 named `shelah`, but TIPNR lists three people called Shelah. The
note should have had its qualifier from the start.

## What Changes

1. **The brief lists shared names.** For each entity of the chapter, `just import`
   lists the other entities of the whole Bible that TIPNR gives the same name, with
   TIPNR's description of each. It is one lookup in the downloaded sources; nothing
   else is read.
2. **A shared name is qualified on first import.** The conventions' rule becomes: if
   the brief lists others sharing an entity's name, the entity gets a qualifier now.
   Choosing it stays a judgement, as today.
3. **`just write` refuses a bare shared name.** It stops if a decided name has no
   qualifier and TIPNR gives that name to another entity.
4. **Renames are removed.** `just write` no longer renames a note, rewrites notes
   linking to an old name, or lists stale chapters. It stops instead if an entity's
   note exists under another name.
5. **The vault is brought in line once.** Genesis 11's decisions give 14 entities a
   name TIPNR shares, and every one gets a qualifier, however well known: six with
   notes (Eber, Milcah, Shelah, Terah, Canaan and Ur) and eight without (Aram, Elam,
   Ham, Noah, Ai, Bethel, Moreh and Shechem).

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`. The change skips specs.

### New Capabilities

None.

### Modified Capabilities

- `vault-model`: a name is shared if the sources give it to another entity anywhere in
  the Bible, not only in the vault.
- `chapter-import`: shared names are listed in the brief and qualified on first
  import, and notes are never renamed.

## Impact

- `internal/brief`: a shared-names lookup and its section in the brief.
- `internal/write`: the rename code goes, and two refusals come in.
- `agent/conventions.md`: "Names and qualifiers" is rewritten.
- `vault/` and `agent/decisions/genesis-11.yaml`: 14 names get their qualifier, six
  notes move, and the links to them follow.
- `establish-open-book`'s "Note names are plain and unique" says "in the vault"; it
  should say "in the sources" when that change is archived.
- `add-map-layer` assumes this change lands first.
