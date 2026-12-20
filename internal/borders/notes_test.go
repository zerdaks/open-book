package borders

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zerdaks/open-book/internal/vault"
	"github.com/zerdaks/open-book/internal/write"
)

var (
	genesis19 = Border{Region: "canaan", RegionName: "Canaan", Verses: []int{19}, Places: []string{"sidon", "gerar", "gaza"}}
	genesis20 = Border{Region: "canaan", RegionName: "Canaan", Verses: []int{20, 21}, Places: []string{"gaza", "gerar", "sidon"}}
)

// canaan19 is genesis19's note with style 1.
const canaan19 = `---
aliases:
  - Canaan (Genesis 10:19)
instance_of: border
border_of: "[[canaan]]"
border_places:
  - "[[sidon]]"
  - "[[gerar]]"
  - "[[gaza]]"
style: 1
verses:
  - "[[genesis-10#^v19|Genesis 10:19]]"
sources:
  - Berean Standard Bible
---
`

// readNotes reads a vault given as paths and contents.
func readNotes(t *testing.T, files map[string]string) []vault.Note {
	t.Helper()

	fsys := fstest.MapFS{}
	for name, contents := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(contents)}
	}

	notes, err := vault.ReadVault(fsys)
	require.NoError(t, err)

	return notes
}

// writeNotes writes genesis-10's borders over a vault.
func writeNotes(t *testing.T, files map[string]string, borders ...Border) Result {
	t.Helper()

	result, problems, err := Notes("genesis-10", borders, readNotes(t, files))
	require.NoError(t, err)
	require.Empty(t, problems)

	return result
}

// places returns valid place notes for Canaan and the places of Genesis 10:19.
func places() map[string]string {
	files := map[string]string{}
	for _, name := range []string{"canaan", "sidon", "gerar", "gaza"} {
		files["places/"+name+".md"] = "---\naliases:\n  - " + name + "\ninstance_of: place\nsources:\n  - TIPNR\n---\n"
	}

	return files
}

// the first write gives a note the vault check accepts, with style 1.
func TestNotes_FirstWrite(t *testing.T) {
	result := writeNotes(t, places(), genesis19)

	assert.Equal(t, Result{Files: []write.File{{Path: "borders/canaan-genesis-10-19.md", Contents: canaan19}}}, result)

	files := places()
	files[result.Files[0].Path] = result.Files[0].Contents
	assert.Empty(t, vault.Check(readNotes(t, files)))
}

// a second description of a region gets the next style, and the first keeps
// its own.
func TestNotes_SecondDescription(t *testing.T) {
	files := places()
	files["borders/canaan-genesis-10-19.md"] = canaan19

	result := writeNotes(t, files, genesis20, genesis19)

	require.Len(t, result.Files, 2)
	assert.Equal(t, "borders/canaan-genesis-10-20.md", result.Files[0].Path)
	assert.Contains(t, result.Files[0].Contents, "style: 2\n")
	assert.Contains(t, result.Files[0].Contents, "  - Canaan (Genesis 10:20–21)\n")
	assert.Equal(t, canaan19, result.Files[1].Contents)
}

// a region's qualifier is left out of the alias, so its brackets do not double.
func TestNotes_QualifiedRegion(t *testing.T) {
	b := genesis19
	b.RegionName = "Canaan (land)"

	result := writeNotes(t, places(), b)

	require.Len(t, result.Files, 1)
	assert.Contains(t, result.Files[0].Contents, "  - Canaan (Genesis 10:19)\n")
}

// a re-run changes nothing, and keeps a style and body edited in the vault.
func TestNotes_Rerun(t *testing.T) {
	files := places()
	files["borders/canaan-genesis-10-19.md"] = canaan19

	assert.Equal(t, canaan19, writeNotes(t, files, genesis19).Files[0].Contents)

	edited := "---\nborder_of: \"[[canaan]]\"\nstyle: 3\n---\nSidon is the north.\n"
	files["borders/canaan-genesis-10-19.md"] = edited

	contents := writeNotes(t, files, genesis19).Files[0].Contents
	assert.Contains(t, contents, "style: 3\n")
	assert.Contains(t, contents, "---\nSidon is the north.\n")
}

// a note no longer in the borders file is removed, and its style is free.
func TestNotes_Removal(t *testing.T) {
	files := places()
	files["borders/canaan-genesis-10-19.md"] = canaan19

	result := writeNotes(t, files, genesis20)

	assert.Equal(t, []string{"borders/canaan-genesis-10-19.md"}, result.Removed)
	require.Len(t, result.Files, 1)
	assert.Contains(t, result.Files[0].Contents, "style: 1\n")
}

// no other note is written or removed, and another chapter's border of the
// region keeps its style.
func TestNotes_OtherNotes(t *testing.T) {
	files := places()
	files["borders/canaan-numbers-34-2.md"] = "---\nborder_of: \"[[canaan]]\"\nstyle: 1\nverses:\n  - \"[[numbers-34#^v2|Numbers 34:2]]\"\n---\n"
	files["borders/judah-genesis-10-19.md"] = "---\nborder_of: \"[[judah]]\"\nstyle: 2\nverses:\n  - \"[[genesis-10#^v19|Genesis 10:19]]\"\n---\n"

	result := writeNotes(t, files, genesis19)

	assert.Equal(t, []string{"borders/judah-genesis-10-19.md"}, result.Removed)
	require.Len(t, result.Files, 1)
	assert.Equal(t, "borders/canaan-genesis-10-19.md", result.Files[0].Path)
	assert.Contains(t, result.Files[0].Contents, "style: 2\n")
}

// two descriptions that start at one verse cannot share a note.
func TestNotes_SharedName(t *testing.T) {
	result, problems, err := Notes("genesis-10", []Border{genesis19, genesis19}, nil)
	require.NoError(t, err)
	assert.Empty(t, result)
	assert.Equal(t, []string{"Canaan: two descriptions start at verse 19: give one note each"}, problems)
}
