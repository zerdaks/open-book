# Tasks

Each rule is one task: add it with a test in which one note breaks it and is refused.
Before a rule is added, it is looked at with the user, who can change or drop it.

## 1. Build

- [x] 1.1 Add `ChapterText`, `Verse`, `Link` and `CrossReference` to `internal/model`, `Chapter.Text`, and a `ChapterText.Validate` without rules; verify with `just lint` and that `TestChapter` still passes
- [x] 1.2 Add `internal/notes` with `Notes` and `Load`, which reads every file into its struct by its folder and fills in a chapter's text, make the loaders in `internal/model` public, and add the package to `.golangci.yml`; verify with a test that all the notes in `vault/` load
- [x] 1.3 Add a function per note type that follows a link, such as `all.Person(abraham.Father)`; verify with a test for a link that has a note and one that has none
- [x] 1.4 Add a `Check` without rules; verify with `just lint`

## 2. Rules on a chapter's text, in `ChapterText.Validate`

- [x] 2.1 A chapter has verses; verify with its test
- [x] 2.2 Verses are numbered in order; verify with its test
- [x] 2.3 Each verse ends with its own ID, such as `^v1`; verify with its test
- [x] 2.4 Highlights are closed; verify with its test
- [x] 2.5 Highlights start and end with a word; verify with its test
- [x] 2.6 No highlight starts or ends inside a link; verify with its test
- [x] 2.7 Links have display text; verify with its test
- [x] 2.8 Cross-reference rows name their verse; verify with its test
- [x] 2.9 Cross-references have a score; verify with its test

## 3. Rules on files, in `notes.Load`

- [x] 3.1 A file has a properties block; verify with its test
- [x] 3.2 File and folder names are lowercase words with hyphens; verify with its test
- [x] 3.3 A file is in one of the seven folders; verify with its test
- [x] 3.4 A chapter's file name is a real chapter, such as `genesis-12`; verify with its test
- [x] 3.5 No two notes share a name; verify with its test
- [x] 3.6 No embeds; verify with its test
- [x] 3.7 No Markdown links; verify with its test
- [x] 3.8 No links to headings; verify with its test
- [x] 3.9 No tags; verify with its test
- [x] 3.10 No text outside chapters: remove it from `people/abraham.md` and `people/shelah-son-of-arphaxad.md`, and the paragraph that allows it from `agent/conventions.md`; verify with its test and that all the notes in `vault/` load

## 4. Rules between notes, in `notes.Check`

- [x] 4.1 A link to a verse points to a real one, if its chapter has a note; verify with its test
- [ ] 4.2 An event or period is not dated before the one it follows; verify with its test
- [ ] 4.3 Spouses, siblings and `said_to_be_the_same_as` are on both notes; verify with its test
- [ ] 4.4 A border's region and places have notes; verify with its test
- [ ] 4.5 Borders of one region have different styles; verify with its test

## 5. Finish

- [ ] 5.1 Verify with `just lint`, `just test`, `just check` and `just build`, and that `Load` and `Check` find no problems in `vault/`
