package source

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

// CrossReference points from one verse to another, or to a range of verses.
type CrossReference struct {
	From    string `yaml:"from,omitempty"` // "Gen.12.1"
	ToFirst string `yaml:"to_first,omitempty"`
	ToLast  string `yaml:"to_last,omitempty"` // the same as ToFirst when it points to one verse
	Votes   int    `yaml:"votes"`             // how relevant readers find it; can be negative
}

// ReadCrossReferences reads cross-references.zip: a header, then one cross-reference per line.
func ReadCrossReferences(archive []byte) ([]CrossReference, error) {
	file, err := unzip(archive, "cross_references.txt")
	if err != nil {
		return nil, fmt.Errorf("cross-references.zip: %w", err)
	}

	header, lines, _ := strings.Cut(string(file), "\n")
	if !strings.HasPrefix(header, "From Verse\t") {
		return nil, errors.New("cross-references.zip: the header is missing")
	}

	listed, err := readInconsistencies()
	if err != nil {
		return nil, err
	}

	verses := listed.Verses["cross-references"]

	var crossReferences []CrossReference

	for line := range strings.Lines(lines) {
		crossReference, err := readCrossReference(strings.TrimRight(line, "\r\n"))
		if err != nil {
			return nil, fmt.Errorf("cross-references.zip: %q: %w", line, err)
		}

		crossReference.From = verses.correct(crossReference.From)
		crossReference.ToFirst = verses.correct(crossReference.ToFirst)
		crossReference.ToLast = verses.correct(crossReference.ToLast)

		crossReferences = append(crossReferences, crossReference)
	}

	return crossReferences, nil
}

// readCrossReference reads a line such as "Gen.12.1<tab>Ps.45.10-Ps.45.11<tab>8".
func readCrossReference(line string) (CrossReference, error) {
	fields := strings.Split(line, "\t")
	if len(fields) != 3 {
		return CrossReference{}, errors.New("not three fields")
	}

	first, last, isRange := strings.Cut(fields[1], "-")
	if !isRange {
		last = first
	}

	votes, err := strconv.Atoi(fields[2])
	if err != nil {
		return CrossReference{}, fmt.Errorf("votes: %w", err)
	}

	return CrossReference{From: fields[0], ToFirst: first, ToLast: last, Votes: votes}, nil
}

// unzip returns the contents of one file in an archive.
func unzip(archive []byte, name string) ([]byte, error) {
	files, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("unzip: %w", err)
	}

	file, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, fmt.Errorf("unzip: %w", err)
	}

	return file, nil
}
