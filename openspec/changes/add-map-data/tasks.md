# Tasks

## 1. Map data

- [x] 1.1 Add `Aliases.ShortName` and `Border.Reference` to `internal/model`, and have its schemas refuse a name with text after its brackets; verify with `just lint`, `just check` and tests of a name with and without brackets, of one with text after them, and of a border with one verse link and with several
- [x] 1.2 Add `BordersOf` to `internal/notes`; verify with `just lint` and a test of the order, including a border that does not list its earliest verse first, and that another region's border is left out
- [ ] 1.3 Add `internal/mapdata` with `Places`; verify with `just lint` and a test with made-up notes of a region with two borders, a border left out, a place with several types, one with none we know, and one with no coordinates
- [ ] 1.4 Compare the result once with what today's code makes, for `vault/` and for a made-up vault with borders, kept out of the repo; verify that the JSON is the same for both
