package sources

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"

	"go.yaml.in/yaml/v3"
)

// Inconsistencies lists where a source's references differ from the Berean
// Standard Bible's. Nothing changes it once read.
type Inconsistencies struct {
	// Verses maps each source's verse to the Berean Standard Bible's.
	Verses map[string]map[string]string `yaml:"verses"`

	verses map[string]map[Ref]Ref
}

// The sources an inconsistency can name.
const (
	sourceCrossReferences = "cross-references"
	sourceTIPNR           = "tipnr"
	sourceTheographic     = "theographic"
	sourceGeocoding       = "geocoding"
)

// ErrInconsistency marks a bad or stale inconsistency.
var ErrInconsistency = errors.New("inconsistencies")

// ReadInconsistencies reads Inconsistencies from YAML, rejecting anything it
// does not know.
func ReadInconsistencies(r io.Reader) (*Inconsistencies, error) {
	var inc Inconsistencies

	decoder := yaml.NewDecoder(r)
	decoder.KnownFields(true)

	if err := decoder.Decode(&inc); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: %w", ErrInconsistency, err)
	}

	inc.verses = map[string]map[Ref]Ref{}

	for _, source := range slices.Sorted(maps.Keys(inc.Verses)) {
		if !slices.Contains([]string{sourceCrossReferences, sourceTIPNR, sourceTheographic, sourceGeocoding}, source) {
			return nil, fmt.Errorf("%w: verses: unknown source %q", ErrInconsistency, source)
		}

		inc.verses[source] = map[Ref]Ref{}

		for from, to := range inc.Verses[source] {
			f, err := parseOSIS(from, 0) // TIPNR numbers a psalm's title as verse 0
			if err != nil {
				return nil, fmt.Errorf("%w: verses: %s: %w", ErrInconsistency, source, err)
			}

			t, err := ParseOSIS(to)
			if err != nil {
				return nil, fmt.Errorf("%w: verses: %s: %w", ErrInconsistency, source, err)
			}

			inc.verses[source][f] = t
		}
	}

	return &inc, nil
}

// check reports entries that no longer apply: a verse the Berean Standard
// Bible has, a target it lacks, or an entry not in used.
func (inc *Inconsistencies) check(verses []Verse, used map[string]bool) error {
	if inc == nil {
		return nil
	}

	have := make(map[Ref]bool, len(verses))
	for _, v := range verses {
		have[v.Ref] = true
	}

	var errs []error

	for _, source := range slices.Sorted(maps.Keys(inc.verses)) {
		for _, name := range slices.Sorted(maps.Keys(inc.Verses[source])) {
			from, _ := parseOSIS(name, 0) // read by ReadInconsistencies
			to := inc.verses[source][from]

			switch {
			case have[from]:
				errs = append(errs, fmt.Errorf("%w: verses: %s: %s is a verse of the Berean Standard Bible",
					ErrInconsistency, source, from))
			case !have[to]:
				errs = append(errs, fmt.Errorf("%w: verses: %s: %s is not a verse of the Berean Standard Bible",
					ErrInconsistency, source, to))
			case !used[source+" "+from.String()]:
				errs = append(errs, fmt.Errorf("%w: verses: %s: no reference to %s is left; the source may have fixed it",
					ErrInconsistency, source, from))
			}
		}
	}

	return errors.Join(errs...)
}

// verse returns where inc moves r, recording the entry in used.
func (inc *Inconsistencies) verse(source string, r Ref, used map[string]bool) Ref {
	if inc == nil {
		return r
	}

	to, ok := inc.verses[source][r]
	if !ok {
		return r
	}

	used[source+" "+r.String()] = true

	return to
}
