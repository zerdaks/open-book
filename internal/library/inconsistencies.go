package library

import (
	_ "embed" // for inconsistenciesYAML
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Inconsistencies lists where a source's references differ from the Berean
// Standard Bible's, how to read the names it marks up, and what its links to
// no record mean. Nothing changes it once read.
type Inconsistencies struct {
	// Verses maps each source's verse to the Berean Standard Bible's.
	Verses map[string]map[string]string `yaml:"verses"`
	// Names maps each source's marked-up name to the plain one, or to "" to
	// leave it as it is, which no alias can be.
	Names map[string]map[string]string `yaml:"names"`
	// Relations maps each source's link that names no record to the record
	// it means, or to "" to leave it as it is.
	Relations map[string]map[string]string `yaml:"relations"`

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

// nameMarks are the characters TIPNR marks up names with, such as
// "(Mount )Seir" and "Valley of/ Salt".
const nameMarks = "()/"

// InconsistenciesFile is the built-in file's path, as errors name it.
const InconsistenciesFile = "internal/library/inconsistencies.yaml"

//go:embed inconsistencies.yaml
var inconsistenciesYAML string

// BuiltInInconsistencies reads the built-in file.
func BuiltInInconsistencies() io.Reader {
	return strings.NewReader(inconsistenciesYAML)
}

// capitalized matches a name whose first letter is a capital.
var capitalized = regexp.MustCompile(`^\P{L}*\p{Lu}`)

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

	for source, names := range inc.Names {
		if source != sourceTIPNR {
			return nil, fmt.Errorf("%w: names: unknown source %q", ErrInconsistency, source)
		}

		for from, to := range names {
			if strings.ContainsAny(to, nameMarks) {
				return nil, fmt.Errorf("%w: names: %s: %q is still marked up as %q", ErrInconsistency, source, from, to)
			}
		}
	}

	for source := range inc.Relations {
		if source != sourceTIPNR {
			return nil, fmt.Errorf("%w: relations: unknown source %q", ErrInconsistency, source)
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

	for _, source := range slices.Sorted(maps.Keys(inc.Names)) {
		for _, name := range slices.Sorted(maps.Keys(inc.Names[source])) {
			if !used[source+" "+name] {
				errs = append(errs, fmt.Errorf("%w: names: %s: no name is written %q; the source may have fixed it",
					ErrInconsistency, source, name))
			}
		}
	}

	for _, source := range slices.Sorted(maps.Keys(inc.Relations)) {
		for _, id := range slices.Sorted(maps.Keys(inc.Relations[source])) {
			if !used[source+" "+id] {
				errs = append(errs, fmt.Errorf("%w: relations: %s: %q is a record or no link names it; the source may have fixed it",
					ErrInconsistency, source, id))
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

// name returns the plain form of a marked-up name, recording the entry in
// used. A capitalized one that inc does not list is an error; the others are
// phrases, such as "men of/ Tob".
func (inc *Inconsistencies) name(source, name string, used map[string]bool) (string, error) {
	if inc == nil || !strings.ContainsAny(name, nameMarks) || !capitalized.MatchString(name) {
		return name, nil
	}

	plain, ok := inc.Names[source][name]
	if !ok {
		return "", fmt.Errorf("%w: names: %s: %q is not listed", ErrInconsistency, source, name)
	}

	used[source+" "+name] = true

	if plain == "" {
		return name, nil
	}

	return plain, nil
}

// relation returns the record a link names, as inc lists it for a link to no
// record in records, recording the entry in used.
func (inc *Inconsistencies) relation(source, id string, records, used map[string]bool) (string, error) {
	if inc == nil || records[id] {
		return id, nil
	}

	to, ok := inc.Relations[source][id]
	if !ok {
		return "", fmt.Errorf("%w: relations: %s: %q names no record and is not listed", ErrInconsistency, source, id)
	}

	used[source+" "+id] = true

	switch {
	case to == "":
		return id, nil
	case !records[to]:
		return "", fmt.Errorf("%w: relations: %s: %q is not a record either", ErrInconsistency, source, to)
	}

	return to, nil
}
