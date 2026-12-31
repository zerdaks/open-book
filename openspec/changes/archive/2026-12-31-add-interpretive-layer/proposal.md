# Proposal

> Status: not built. Replaced by a lighter design.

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
   sources: "[[3-enoch]]"                       # P248
   verses: "4:2"                                # P958, in the work's own system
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
   review. It is in the notes' schemas in `internal/model`, so `just check` enforces it.
   Tradition tags start with `tradition/`, can nest, such as
   `tradition/christian/reformed`, and go on the work, not the claim. A work's claims take
   its traditions.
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

   | Step    | Chapters                        | Claims                           |
   | ------- | ------------------------------- | -------------------------------- |
   | fetch   | `just fetch`                    | `just fetch-works`               |
   | gather  | `just import <chapter>`         | none                             |
   | input   | `/add-chapter <chapter>`        | `/add-claim "<sentence>"`        |
   | read    | the `/add-chapter` skill        | the `/add-claim` skill           |
   | search  | none                            | agent, in the fetched works      |
   | confirm | none                            | you choose which matches to add  |
   | decide  | `docs/decisions/<chapter>.yaml` | `docs/claims/<claim>.yaml`       |
   | check   | `just check`                    | `just check`                     |
   | log     | `docs/chapters.md`              | `docs/claims.md`                 |
   | write   | `just write`                    | `just write-claims <claim>`      |
   | review  | you, uncommitted                | you, uncommitted                 |

7. **The reading site:**
   - Claims sit in the margin beside their verse, stacked with the other notes, with
     the same "+" overflow and one pill to show or hide them, and link to their pages.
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
| 7  | Book of Enoch                                        | Charles (SPCK, 1917)                                    | Gutenberg 77935                        |
| 8  | Talmud: Sanhedrin                                    | Rodkinson (1902)                                        | archive.org neweditionbabyl13taubgoog  |
| 9  | Talmud: Chagigah                                     | Rodkinson (1896)                                        | archive.org babyloniantalmud06rodk     |
| 10 | Pseudo-Dionysius, Divine Names and Mystical Theology | Parker (1897)                                           | archive.org worksofdionysius00pseu     |
| 11 | Corpus Hermeticum                                    | Everard, The Divine Pymander (Redway, 1884)             | archive.org b2487839x                  |
| 12 | Jubilees                                             | Charles (1902)                                          | archive.org bookofjubileesor00char     |
| 13 | Newman, The Patristical Idea of Antichrist           | Original, in Discussions and Arguments (Longmans, 1911) | archive.org discussionsargum00newmrich |
| 14 | Zohar: Bereshit 15a, 37b                             | Sperling and Simon (Soncino, 1931)                      | archive.org, once a free scan is up    |
| 15 | Zohar: Introduction 2a, 5a                           | Sperling and Simon (Soncino, 1931)                      | archive.org, once a free scan is up    |
| 16 | Talmud: Berakhot                                     | Gap                                                     | Gap                                    |
| 17 | Talmud: Sotah                                        | Gap                                                     | Gap                                    |
| 18 | Shaar HaGilgulim                                     | Gap                                                     | Gap                                    |
| 19 | Philotheus of Pskov, letter to Vasili III            | Gap                                                     | Gap                                    |

## Capabilities

Provisional. These build on `establish-open-book`. The change skips specs.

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
- `just check` learns the claim, work and item notes and the tag whitelist, from new
  schemas in `internal/model`, and from rules in `rules` for what compares files.
- `CREDITS.md` gains a table for works. CC BY-SA texts are compatible with the vault's
  CC BY-SA 4.0.
