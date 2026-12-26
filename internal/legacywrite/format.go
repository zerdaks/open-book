package legacywrite

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/zerdaks/open-book/internal/library"
	"github.com/zerdaks/open-book/internal/vault"
)

// property is one line of a note's front matter.
type property struct {
	name  string
	value *yaml.Node
}

func text(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
}

// quoted writes a string in double quotes, as the conventions write links.
func quoted(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s, Style: yaml.DoubleQuotedStyle}
}

func number(n int) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.Itoa(n)}
}

func list(items []string, write func(string) *yaml.Node) *yaml.Node {
	node := &yaml.Node{Kind: yaml.SequenceNode}
	for _, item := range items {
		node.Content = append(node.Content, write(item))
	}

	return node
}

// note writes a note: its front matter, then its body.
func note(properties []property, body string) (string, error) {
	front := &yaml.Node{Kind: yaml.MappingNode}
	for _, p := range properties {
		front.Content = append(front.Content, text(p.name), p.value)
	}

	var b strings.Builder

	b.WriteString("---\n")

	encoder := yaml.NewEncoder(&b)
	encoder.SetIndent(2)

	if err := encoder.Encode(front); err != nil {
		return "", fmt.Errorf("front matter: %w", err)
	}

	if err := encoder.Close(); err != nil {
		return "", fmt.Errorf("front matter: %w", err)
	}

	b.WriteString("---\n" + body)

	return b.String(), nil
}

// verseLink links to the first verse of a passage and displays the whole
// reference, such as "[[acts-7#^v2|Acts 7:2–6]]".
func verseLink(from, to library.Ref) string {
	book, _ := library.BookOf(from.Book) // a Ref always has a known book

	display := fmt.Sprintf("%s %d:%d", book.Name(), from.Chapter, from.Verse)

	switch {
	case to == from:
	case to.Book != from.Book:
		end, _ := library.BookOf(to.Book)
		display += fmt.Sprintf("–%s %d:%d", end.Name(), to.Chapter, to.Verse)
	case to.Chapter != from.Chapter:
		display += fmt.Sprintf("–%d:%d", to.Chapter, to.Verse)
	default:
		display += fmt.Sprintf("–%d", to.Verse)
	}

	return fmt.Sprintf("[[%s-%d#%s|%s]]", book.Slug(), from.Chapter, vault.VerseBlockID(from.Verse), display)
}

// passages writes one link per run of consecutive verses, in canonical order.
func passages(refs []library.Ref) []string {
	order := make(map[string]int, len(library.Books))
	for i, b := range library.Books {
		order[b.OSIS] = i
	}

	refs = slices.Clone(refs)
	slices.SortFunc(refs, func(x, y library.Ref) int {
		return cmp.Or(cmp.Compare(order[x.Book], order[y.Book]), cmp.Compare(x.Chapter, y.Chapter),
			cmp.Compare(x.Verse, y.Verse))
	})
	refs = slices.Compact(refs)

	var links []string

	for start := 0; start < len(refs); {
		end := start

		for end+1 < len(refs) && refs[end+1] == (library.Ref{
			Book: refs[end].Book, Chapter: refs[end].Chapter, Verse: refs[end].Verse + 1,
		}) {
			end++
		}

		links = append(links, verseLink(refs[start], refs[end]))
		start = end + 1
	}

	return links
}

var (
	// Theographic dates are a year, such as "-1920", or a day, such as
	// "0030-05-01".
	dateYear = regexp.MustCompile(`^(-?\d+)(?:-\d+-\d+)?$`)
	// Its durations are amounts of years, months, weeks and days, such as
	// "7Y6M" or "40D".
	duration       = regexp.MustCompile(`^(?:\d+(?:\.\d+)?[YMWD])+$`)
	durationAmount = regexp.MustCompile(`(\d+(?:\.\d+)?)([YMWD])`)
	perYear        = map[string]float64{"Y": 1, "M": 12, "W": 52, "D": 365}
)

// parseYear reads the year of a Theographic date. Theographic counts years as
// astronomers do, with a year 0 for 1 BC: its creation in -4003 is Ussher's
// 4004 BC.
func parseYear(date string) (int, bool) {
	m := dateYear.FindStringSubmatch(date)
	if m == nil {
		return 0, false
	}

	year, err := strconv.Atoi(m[1])

	return year, err == nil
}

// historical converts an astronomical year to the conventions' years, which
// have no year 0: 1 BC is -1.
func historical(year int) int {
	if year <= 0 {
		return year - 1
	}

	return year
}

// wholeYears returns how many full years a Theographic duration lasts.
func wholeYears(s string) (int, bool) {
	if s == "" {
		return 0, true
	}

	if !duration.MatchString(s) {
		return 0, false
	}

	years := 0.0

	for _, m := range durationAmount.FindAllStringSubmatch(s, -1) {
		amount, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return 0, false
		}

		years += amount / perYear[m[2]]
	}

	return int(years), true
}

// coordinates turns OpenBible.info's "longitude,latitude" into the
// conventions' latitude then longitude, digits unchanged.
func coordinates(lonLat string) (*yaml.Node, bool) {
	lon, lat, ok := strings.Cut(lonLat, ",")
	node := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}

	for _, s := range []string{strings.TrimSpace(lat), strings.TrimSpace(lon)} {
		if _, err := strconv.ParseFloat(s, 64); err != nil {
			return nil, false
		}

		node.Content = append(node.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: s})
	}

	return node, ok
}
