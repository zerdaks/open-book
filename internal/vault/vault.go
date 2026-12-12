// Package vault reads and writes the notes of the Open Book vault.
package vault

import (
	"strconv"
	"strings"
)

// VerseBlockID returns the Obsidian block ID that ends verse n's line in a
// chapter note, such as "^v12" for verse 12.
func VerseBlockID(n int) string {
	return "^v" + strconv.Itoa(n)
}

// plainLetters replaces the accented letters names may carry with plain ones.
var plainLetters = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a", "å", "a", "ā", "a", "æ", "ae",
	"ç", "c", "è", "e", "é", "e", "ê", "e", "ë", "e", "ē", "e",
	"ì", "i", "í", "i", "î", "i", "ï", "i", "ī", "i", "ñ", "n",
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ō", "o",
	"ù", "u", "ú", "u", "û", "u", "ü", "u", "ū", "u", "š", "s", "ṣ", "s",
)

// Slug returns the note name for a readable name, such as
// "zechariah-son-of-jehoiada" for "Zechariah (son of Jehoiada)".
func Slug(name string) string {
	var b strings.Builder

	for _, r := range plainLetters.Replace(strings.ToLower(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ', r == '-', r == '–', r == '—':
			b.WriteByte(' ')
		}
	}

	return strings.Join(strings.Fields(b.String()), "-")
}
