// Package source turns the downloaded source files into structs.
package source

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/zerdaks/open-book/internal/bible"
)

// Verse is one verse of the Berean Standard Bible.
type Verse struct {
	Chapter bible.Chapter // holds the book too
	Number  int
	Text    string // empty where the translation leaves the verse out, such as Matthew 17:21
}

// ReadBibleText reads bsb.txt: a header, then one verse per line.
func ReadBibleText(file []byte) ([]Verse, error) {
	_, lines, ok := strings.Cut(string(file), "Verse\tBerean Standard Bible\r\n") // the header's last line
	if !ok {
		return nil, errors.New("bsb.txt: the header is missing")
	}

	var verses []Verse

	for line := range strings.Lines(lines) {
		verse, err := readVerse(strings.TrimRight(line, "\r\n"))
		if err != nil {
			return nil, fmt.Errorf("bsb.txt: %q: %w", line, err)
		}

		verses = append(verses, verse)
	}

	return verses, nil
}

// readVerse reads a line such as "Genesis 12:1<tab>Then the LORD said to Abram…".
func readVerse(line string) (Verse, error) {
	fields := strings.Split(line, "\t")
	if len(fields) != 2 {
		return Verse{}, errors.New("not two fields")
	}

	name, number, _ := strings.Cut(fields[0], ":")

	// "Genesis 12" is "genesis-12" in package bible
	chapter, err := bible.ParseChapter(strings.ReplaceAll(strings.ToLower(name), " ", "-"))
	if err != nil {
		return Verse{}, err
	}

	verse, err := strconv.Atoi(number)
	if err != nil {
		return Verse{}, fmt.Errorf("verse number: %w", err)
	}

	return Verse{Chapter: chapter, Number: verse, Text: fields[1]}, nil
}
