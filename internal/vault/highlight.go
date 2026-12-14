package vault

import "strings"

// HighlightMark opens and closes a highlight in a verse, as Obsidian writes
// it: "==a name for ourselves==".
const HighlightMark = "=="

// WithoutHighlights returns a verse's text without the marks of its
// highlights.
func WithoutHighlights(text string) string {
	return strings.ReplaceAll(text, HighlightMark, "")
}
