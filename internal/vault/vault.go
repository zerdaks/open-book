// Package vault reads and writes the notes of the Open Book vault.
package vault

import "strconv"

// VerseBlockID returns the Obsidian block ID that ends verse n's line in a
// chapter note, such as "^v12" for verse 12.
func VerseBlockID(n int) string {
	return "^v" + strconv.Itoa(n)
}
