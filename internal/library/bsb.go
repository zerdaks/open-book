package library

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Verse is one verse of the Berean Standard Bible.
type Verse struct {
	Ref  Ref
	Text string
}

// ReadBSB reads bsb.txt: a few header lines, then one verse per line, its
// reference and text separated by a tab, such as
// "Genesis 12:1<tab>Then the LORD said to Abram, …".
func ReadBSB(r io.Reader) ([]Verse, error) {
	var verses []Verse

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for line := 1; scanner.Scan(); line++ {
		ref, text, ok := strings.Cut(strings.TrimPrefix(scanner.Text(), "\ufeff"), "\t")
		if !ok {
			continue // a header line without a tab
		}

		parsed, err := parseBSB(ref)
		if err != nil {
			if len(verses) == 0 {
				continue // a header line with a tab, such as "Verse<tab>Berean Standard Bible"
			}

			return nil, fmt.Errorf("bsb.txt line %d: %w", line, err)
		}

		verses = append(verses, Verse{Ref: parsed, Text: strings.TrimRight(text, " \r")})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("bsb.txt: %w", err)
	}

	return verses, nil
}
