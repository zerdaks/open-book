# Test fixtures

Short excerpts of each source file, cut from the copies `openbook fetch` downloaded on
2026-12-11, so the readers are tested against the real formats. Records are kept whole
but long lists are shortened. Each source's author and licence are in `CREDITS.md`.

| File                                       | Excerpt                                                                                     |
| ------------------------------------------ | ------------------------------------------------------------------------------------------- |
| `bsb.txt`                                  | the header, Genesis 12:1–5, 1 Samuel 1:1 and Psalm 3:1                                      |
| `tipnr.txt`                                | the first three lines, then Abraham and Haran (the city)                                    |
| `theographic-*.json`                       | one record each: Abraham, Haran, the event of Genesis 12:4, the tribe of Levi, Genesis 12:4 |
| `cross-references.zip`                     | the header and three lines: a single verse, a range and negative votes                      |
| `geocoding-ancient.jsonl`, `-modern.jsonl` | Haran, and the modern site Harran                                                           |

`inconsistencies.yaml` lists the links of the `tipnr.txt` excerpt to the records it leaves out, so
the tests can load it.
