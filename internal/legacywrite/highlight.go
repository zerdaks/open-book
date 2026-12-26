package legacywrite

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/zerdaks/open-book/internal/vault"
)

var errHighlight = errors.New("highlight")

// linkedWords matches a link in a verse, such as [[abraham|Abram]], and the
// words it shows.
var linkedWords = regexp.MustCompile(`\[\[[^\[\]|]*\|([^\[\]]*)\]\]`)

// highlightedVerses returns the text of the verses the user highlighted in a
// chapter's note, by number.
func highlightedVerses(slug string, notes []vault.Note) map[int]string {
	verses := map[int]string{}

	for _, n := range notes {
		if !n.IsChapter() || n.Name != slug {
			continue
		}

		for _, v := range n.Verses {
			if strings.Contains(v.Text, vault.HighlightMark) {
				verses[v.Number] = v.Text
			}
		}
	}

	return verses
}

// highlight marks in a verse's text the words that old, its text in the vault,
// highlights. If the translation's words have changed since, the highlighted
// ones must still be there, once.
func highlight(text, old string) (string, error) {
	// Every second part is highlighted.
	parts := strings.Split(linkedWords.ReplaceAllString(old, "$1"), vault.HighlightMark)
	if len(parts)%2 == 0 {
		return "", fmt.Errorf("%w: one is not closed", errHighlight)
	}

	plain := linkedWords.ReplaceAllString(text, "$1")
	unchanged := plain == strings.Join(parts, "")

	var spans []span

	at := 0

	for i, words := range parts {
		start := at
		at += len(words)

		if i%2 == 0 {
			continue
		}

		if !unchanged {
			if strings.Count(plain, words) != 1 {
				return "", fmt.Errorf("%w: the text has changed, and %q is not in it once: highlight it again", errHighlight, words)
			}

			start = strings.Index(plain, words)
		}

		spans = append(spans, aroundLinks(text, span{start, start + len(words)}))
	}

	slices.SortFunc(spans, func(a, b span) int { return cmp.Compare(a.start, b.start) })

	for i := 1; i < len(spans); i++ {
		if spans[i].start < spans[i-1].end {
			return "", fmt.Errorf("%w: two now overlap: highlight the verse again", errHighlight)
		}
	}

	var b strings.Builder

	last := 0

	for _, s := range spans {
		b.WriteString(text[last:s.start] + vault.HighlightMark + text[s.start:s.end] + vault.HighlightMark)
		last = s.end
	}

	b.WriteString(text[last:])

	return b.String(), nil
}

// aroundLinks converts a span of a verse's words to one of its text with links.
// A link the span covers only part of is taken in whole.
func aroundLinks(text string, words span) span {
	at := words
	removed := 0

	for _, m := range linkedWords.FindAllStringSubmatchIndex(text, -1) {
		start := m[0] - removed
		end := start + m[3] - m[2]
		markup := m[1] - m[0] - (m[3] - m[2])

		if words.start >= end {
			at.start += markup
		} else if words.start > start {
			at.start = m[0]
		}

		if words.end >= end {
			at.end += markup
		} else if words.end > start {
			at.end = m[1]
		}

		removed += markup
	}

	return at
}
