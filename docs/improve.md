# Improve

Logged by /improve so it doesn't repeat itself, newest first. Entries start as proposed; a run marks them built or rejected and records the evidence.

Columns: date | commit found at | files | title - description | status | evidence | lessons

- 2026-12-14 | 94b4bce | internal/site/site.go | Explain verses the translation leaves out - bsb.txt has 16 verses with a number and no text, such as Matthew 17:21 and Acts 8:37, and `chapterPage` writes each as a bare number, so a reader sees a blank verse with no reason. Check: list the empty verses with `grep -E '^[^:]+:[0-9]+.$' tmp/sources/bsb.txt`, then read how `chapterPage` writes a verse with no text | built | `just test` and `just lint` pass; the new test failed before the fix; all 1,189 chapters generated, 16 empty verses noted and none bare | Lessons: none
- 2026-12-14 | 94b4bce | internal/sources/tipnr.go internal/sources/ref.go internal/brief/render.go | Read TIPNR's comma-joined references - `addForm` splits references on ";" only, so "Num.13.8,16" (Joshua), "Exo.1.13, Exo.1.19" (Egypt) and "Mat.5.47, Mat.6.7" (Gentile) go to `Unread`, which no command reports, and the briefs silently lack those names. Check: `grep -rn Unread internal cmd` finds no reader outside tests | proposed | Unfixed, still open | Lessons: none
