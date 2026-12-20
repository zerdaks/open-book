# Proposal

> Status: proposal only.

## Why

The vault records what the Bible says. It has no place for what other texts claim it
means.

Test case: Genesis 5:24 says God "took" Enoch, and 3 Enoch says Enoch became the angel
Metatron. Today the vault can hold Enoch and the verse, but not 3 Enoch, not Metatron,
and not the claim that links them.

## What Changes

1. **Two sides.** Everything the Bible names stays on the Bible side, unchanged. A new
   folder, `vault/claims/`, holds everything else. The Bible side never links to
   claims.
2. **Three kinds of note under `claims/`:**
   - **Claims.** One statement from one primary text, pinned to a passage and about
     one or more verses. Commentators, lectures and videos are never a claim's source,
     only its supporting material.
   - **Works.** The primary texts, such as 3 Enoch. Each work has its own folder,
     holding the work's note, named after the folder, and its claims.
   - **Items.** What claims are about that the Bible does not name, such as Metatron.
     They sit in type folders named after their instance of, added only when needed
     and mirroring the vault's folders where one fits, such as `claims/angels/`.

   ```
   vault/claims/
   +-- works/3-enoch/
   |   +-- 3-enoch.md
   |   +-- enoch-is-metatron-3-enoch.md
   +-- angels/
       +-- metatron.md
   ```

3. **Data follows Wikidata.** Every item has its own note, and links run from the
   claim to its work, verses and items:

   ```yaml
   # claims/works/3-enoch/enoch-is-metatron-3-enoch.md
   stated_in: "[[3-enoch]]"                     # P248
   section_verse_paragraph_or_clause: "4:2"     # P958, in the work's own system
   main_subject:                                # P921
     - "[[genesis-5#^v24]]"
     - "[[enoch]]"
     - "[[metatron]]"
   reference_url:                               # P854, supporting material
     - https://youtube.com/...
   ```

   The claim's body quotes its passage. Its file name states the claim and ends with
   its work. Work and item notes have an instance of, Wikidata properties and a Q
   number, like existing notes. Their claims are backlinks, never listed.
   Claims never link to each other: claims about the same verse or entry are shown side
   by side, and that is how they relate.
4. **Tags.** Tags group related claims and come from a whitelist, which grows on
   review. `openbook check` enforces it, so it sits beside that code. Tradition tags
   start with `tradition/`, can nest, such as `tradition/christian/reformed`, and go on
   the work, not the claim. A work's claims take its traditions.
5. **When a claim can be added.** Once at least one chapter it points to is imported.
   Links to verses and entities not yet imported are written anyway and stay unresolved
   until their chapters come in, as they do today.
6. **Adding claims** adds one claim at a time, from a sentence you give, such as
   `/add-claim "Enoch became the angel Metatron"`. The agent searches the fetched works
   for passages that make the claim, lists them, and asks which to add; if none does, it
   says so and stops. It then decides the passage, verses, items and name, and the tool
   writes the note, copying the quote from the fetched text so the agent never types
   one. The agent links a verse only when the passage cites it or plainly speaks about
   it. The pipeline is its own, beside the chapter import's, with its own Go package,
   and shares only `just check`, which checks the whole vault.

   | Step    | Chapters                         | Claims                            |
   | ------- | -------------------------------- | --------------------------------- |
   | fetch   | `just fetch`                     | `just fetch-works`                |
   | input   | `/add-chapter <chapter>`         | `/add-claim "<sentence>"`         |
   | gather  | `just import <chapter>`          | none                              |
   | read    | `agent/conventions.md`           | `agent/claims.md`                 |
   | search  | none                             | agent, in the fetched works       |
   | confirm | none                             | you choose which matches to add   |
   | decide  | `agent/decisions/<chapter>.yaml` | `agent/claims/<claim>.yaml`       |
   | write   | `just write <chapter>`           | `just write-claims <claim>`       |
   | check   | `just check`                     | `just check`                      |
   | report  | `agent/reports/<chapter>.md`     | `agent/claims/reports/<claim>.md` |
   | review  | you, uncommitted                 | you, uncommitted                  |

7. **The reading site:**
   - Claims sit in the margin beside their verse, stacked with the other notes, with
     the same "+" overflow and one pill, and open in the side panel.
   - Each claim, work and item has a small page. A claim's page has a plain "Claim"
     pill, and shows its source, passage, traditions and links to everything it is
     about. Works and items have an outline pill named by their instance of, and list
     their claims grouped by tradition.
   - Bible entry pages, such as Enoch's, list the claims about them, grouped by
     tradition, worked out from backlinks.
   - There is no claims page, so pages under `claims/` show just "Open Book" in the
     header, like chapters.
   - Only tradition tags show on the site.
8. **Sources.** Bible sources come straight from their publishers. The texts behind
   claims are English translations from Gutenberg or archive.org, and archive.org only
   when its scan is of a reputable printed edition. Works are credited in `CREDITS.md`,
   in a table of their own.

## Seed

The works the user's notes already use with respect to the Bible, from an audit of every
note except the briefs. All are English translations in the public domain in the US; the
Soncino Zohar from 1 January 2027. The first imports go note by note through it.

| #  | Work                                                 | Translation                                             | Online source                          |
| -- | ---------------------------------------------------- | ------------------------------------------------------- | -------------------------------------- |
| 1  | Milton, Paradise Lost                                | Original                                                | Gutenberg 26                           |
| 2  | Newton, Observations upon the Prophecies             | Original                                                | Gutenberg 16878                        |
| 3  | Augustine, City of God                               | Dods                                                    | Gutenberg 45304, 45305                 |
| 4  | Quran                                                | Rodwell                                                 | Gutenberg 3434                         |
| 5  | Aquinas, Summa Theologica                            | English Dominican Fathers                               | Gutenberg 17611, 17897, 18755, 19950   |
| 6  | Enuma Elish                                          | King (1921)                                             | Gutenberg 9914                         |
| 7  | Twain, The Innocents Abroad                          | Original                                                | Gutenberg 3176                         |
| 8  | Book of Enoch                                        | Charles (SPCK, 1917)                                    | Gutenberg 77935                        |
| 9  | Talmud: Sanhedrin                                    | Rodkinson (1902)                                        | archive.org neweditionbabyl13taubgoog  |
| 10 | Talmud: Chagigah                                     | Rodkinson (1896)                                        | archive.org babyloniantalmud06rodk     |
| 11 | Pseudo-Dionysius, Divine Names and Mystical Theology | Parker (1897)                                           | archive.org worksofdionysius00pseu     |
| 12 | Corpus Hermeticum                                    | Everard, The Divine Pymander (Redway, 1884)             | archive.org b2487839x                  |
| 13 | Jubilees                                             | Charles (1902)                                          | archive.org bookofjubileesor00char     |
| 14 | Newman, The Patristical Idea of Antichrist           | Original, in Discussions and Arguments (Longmans, 1911) | archive.org discussionsargum00newmrich |
| 15 | Zohar: Bereshit 15a, 37b                             | Sperling and Simon (Soncino, 1931)                      | archive.org, once a free scan is up    |
| 16 | Zohar: Introduction 2a, 5a                           | Sperling and Simon (Soncino, 1931)                      | archive.org, once a free scan is up    |
| 17 | Talmud: Berakhot                                     | Gap                                                     | Gap                                    |
| 18 | Talmud: Sotah                                        | Gap                                                     | Gap                                    |
| 19 | Shaar HaGilgulim                                     | Gap                                                     | Gap                                    |
| 20 | Philotheus of Pskov, letter to Vasili III            | Gap                                                     | Gap                                    |

## Capabilities

Provisional. These depend on the capabilities of `establish-open-book`, which are not
yet archived into `openspec/specs/`. The change skips specs.

### New Capabilities

- `claims`: claim, work and item notes under `vault/claims/`, their properties and
  tags.
- `claim-import`: adding one claim at a time from a sentence, through its own skill,
  reviewed like chapter imports.

### Modified Capabilities

- `reading-site`: claims in the margin, pages for claims, works and items, and claims
  on Bible entry pages.

## Impact

- The Bible side, `/add-chapter`, `just import` and `just write` are unchanged.
- `openbook check` learns the claim, work and item notes and the tag whitelist.
- `CREDITS.md` gains a table for works. CC BY-SA texts are compatible with the vault's
  CC BY-SA 4.0.
