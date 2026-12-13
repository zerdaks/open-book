package site

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zerdaks/open-book/internal/vault"
)

// an event with no date comes after the dated event it follows.
func TestPages_Timeline(t *testing.T) {
	pages := fixturePages(t)

	assert.Contains(t, pages["events/journey-from-haran-to-canaan.md"], `## Timeline

Traditional chronology

1. _2092 BC_ [Journey from Ur to Haran](/events/journey-from-ur-to-haran/)
2. **Journey from Haran to Canaan**
`)
	assert.NotContains(t, pages["periods/patriarchal-age.md"], "## Timeline", "it is the only period")
	assert.NotContains(t, pages["people/abraham.md"], "## Timeline")
}

// a timeline shows the three events on each side, and no label without dates.
func TestPages_TimelineNearby(t *testing.T) {
	notes := make([]vault.Note, 0, 9)
	for i := 1; i <= 9; i++ {
		notes = append(notes, note(t, fmt.Sprintf("events/e%d.md", i),
			fmt.Sprintf("---\naliases:\n  - E%d\ninstance_of: event\npoint_in_time: %d\n---\n", i, i)))
	}

	pages := pagesOf(t, notes)
	assert.Contains(t, pages["events/e5.md"], "\n\n1. _AD 2_ [E2](/events/e2/)\n2. _AD 3_ [E3](/events/e3/)\n"+
		"3. _AD 4_ [E4](/events/e4/)\n4. _AD 5_ **E5**\n5. _AD 6_ [E6](/events/e6/)\n"+
		"6. _AD 7_ [E7](/events/e7/)\n7. _AD 8_ [E8](/events/e8/)\n")
	assert.NotContains(t, pages["events/e5.md"], "/events/e1/")
	assert.Contains(t, pages["events/e1.md"], "\n\n1. _AD 1_ **E1**\n")

	undated := pagesOf(t, []vault.Note{
		note(t, "events/a.md", "---\naliases:\n  - A\ninstance_of: event\n---\n"),
		note(t, "events/b.md", "---\naliases:\n  - B\ninstance_of: event\n---\n"),
	})
	assert.Contains(t, undated["events/a.md"], "## Timeline\n\n1. **A**\n")
}
