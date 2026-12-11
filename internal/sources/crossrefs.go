package sources

import (
	"archive/zip"
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// CrossReference is one cross-reference from OpenBible.info: a verse, the
// verse or range it points to, and how relevant readers voted it.
type CrossReference struct {
	From Ref
	// To is the first verse pointed to, and ToEnd the last; they are equal
	// when the reference is to a single verse.
	To    Ref
	ToEnd Ref
	// Votes is the relevance score, which can be negative.
	Votes int
}

// crossReferencesFile is the file inside cross-references.zip.
const crossReferencesFile = "cross_references.txt"

var errNoCrossReferences = errors.New("no " + crossReferencesFile + " in archive")

// ReadCrossReferencesZip reads the cross_references.txt inside
// cross-references.zip, as published.
func ReadCrossReferencesZip(path string) ([]CrossReference, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	defer func() { _ = archive.Close() }() // only read from, so nothing to report

	for _, f := range archive.File {
		if f.Name != crossReferencesFile {
			continue
		}

		r, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		defer func() { _ = r.Close() }()

		return ReadCrossReferences(r)
	}

	return nil, fmt.Errorf("%s: %w", path, errNoCrossReferences)
}

// ReadCrossReferences reads cross_references.txt: a header line, then one
// cross-reference per line, such as "Gen.1.1<tab>Prov.8.22-Prov.8.30<tab>59".
func ReadCrossReferences(r io.Reader) ([]CrossReference, error) {
	var refs []CrossReference

	scanner := bufio.NewScanner(r)

	for line := 1; scanner.Scan(); line++ {
		if line == 1 {
			continue // "From Verse<tab>To Verse<tab>Votes<tab>…"
		}

		ref, err := parseCrossReference(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", crossReferencesFile, line, err)
		}

		refs = append(refs, ref)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", crossReferencesFile, err)
	}

	return refs, nil
}

var errCrossReference = errors.New("not a cross-reference")

func parseCrossReference(line string) (CrossReference, error) {
	fields := strings.Split(strings.TrimRight(line, "\r"), "\t")
	if len(fields) < 3 {
		return CrossReference{}, fmt.Errorf("%w: %q", errCrossReference, line)
	}

	from, err := ParseOSIS(fields[0])
	if err != nil {
		return CrossReference{}, err
	}

	start, end, isRange := strings.Cut(fields[1], "-")

	to, err := ParseOSIS(start)
	if err != nil {
		return CrossReference{}, err
	}

	toEnd := to
	if isRange {
		if toEnd, err = ParseOSIS(end); err != nil {
			return CrossReference{}, err
		}
	}

	votes, err := strconv.Atoi(fields[2])
	if err != nil {
		return CrossReference{}, fmt.Errorf("%w: votes in %q", errCrossReference, line)
	}

	return CrossReference{From: from, To: to, ToEnd: toEnd, Votes: votes}, nil
}
