package site

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/vault"
)

func person(t *testing.T, name, properties string) vault.Note {
	t.Helper()

	return note(t, "people/"+name+".md", "---\naliases:\n  - "+name+"\n"+properties+"---\n")
}

// a child of two descendants is under both, with its own children once, and an
// ancestor with no note is plain text.
func TestPages_FamilyTree(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		person(t, "terah", "father: \"[[nahor]]\"\n"),
		person(t, "abraham", "father: \"[[terah]]\"\n"),
		person(t, "sarah", "father: \"[[terah]]\"\n"),
		person(t, "isaac", "father: \"[[abraham]]\"\nmother: \"[[sarah]]\"\n"),
		person(t, "jacob", "father: \"[[isaac]]\"\n"),
		person(t, "ishmael", "mother: \"[[hagar]]\"\n"),
		person(t, "lot", ""),
	})

	assert.Contains(t, pages["people/terah.md"], `## Family tree

1. Nahor
2. **terah**

- [abraham](/people/abraham/)
  - [isaac](/people/isaac/)
    - [jacob](/people/jacob/)
- [sarah](/people/sarah/)
  - [isaac](/people/isaac/)
`)
	assert.Contains(t, pages["people/jacob.md"], "1. Nahor\n2. [terah](/people/terah/)\n"+
		"3. [abraham](/people/abraham/)\n4. [isaac](/people/isaac/)\n5. **jacob**\n")
	assert.Contains(t, pages["people/ishmael.md"], "1. Hagar\n2. **ishmael**\n", "the mother, where no father is recorded")
	assert.NotContains(t, pages["people/lot.md"], "Family tree")
}

// two notes that name each other as father still give a page.
func TestPages_FamilyTreeLoop(t *testing.T) {
	pages := pagesOf(t, []vault.Note{
		person(t, "a", "father: \"[[b]]\"\n"),
		person(t, "b", "father: \"[[a]]\"\n"),
	})

	assert.Contains(t, pages["people/a.md"], "## Family tree")
}
