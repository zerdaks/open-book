// Package library reads the files the vault is imported from.
package library

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
)

// Library holds every source file, read.
type Library struct {
	Verses            []Verse
	TIPNR             []TIPNREntity
	TheographicPeople []TheographicPerson
	TheographicGroups []TheographicGroup
	TheographicPlaces []TheographicPlace
	TheographicEvents []TheographicEvent
	TheographicVerses []TheographicVerse
	CrossReferences   []CrossReference
	AncientPlaces     []AncientPlace
	ModernPlaces      []ModernPlace
}

// LoadChecked is Load with the inconsistencies read from inc, its errors
// naming InconsistenciesFile.
func LoadChecked(fsys fs.FS, inc io.Reader) (*Library, error) {
	i, err := ReadInconsistencies(inc)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", InconsistenciesFile, err)
	}

	lib, err := Load(fsys, i)
	if errors.Is(err, ErrInconsistency) {
		return nil, fmt.Errorf("%s: %w", InconsistenciesFile, err)
	}

	return lib, err
}

// Load reads every file in Files from fsys, the download folder, and applies
// inc, which may be nil. It fails on an unreadable Theographic or
// OpenBible.info reference, and with ErrInconsistency on a stale entry, or a
// marked-up name or a TIPNR link to no record that inc lacks.
func Load(fsys fs.FS, inc *Inconsistencies) (*Library, error) {
	var (
		lib Library
		err error
	)

	read := func(name string, readFile func(io.Reader) error) {
		if err != nil {
			return
		}

		var f fs.File
		if f, err = fsys.Open(name); err != nil {
			err = fmt.Errorf("%w; run just fetch", err)

			return
		}
		defer func() { _ = f.Close() }() // only read from, so nothing to report

		err = readFile(f)
	}

	read("bsb.txt", into(&lib.Verses, ReadBSB))
	read("tipnr.txt", into(&lib.TIPNR, ReadTIPNR))
	read("theographic-people.json", into(&lib.TheographicPeople, ReadTheographicPeople))
	read("theographic-people-groups.json", into(&lib.TheographicGroups, ReadTheographicGroups))
	read("theographic-places.json", into(&lib.TheographicPlaces, ReadTheographicPlaces))
	read("theographic-events.json", into(&lib.TheographicEvents, ReadTheographicEvents))
	read("theographic-verses.json", into(&lib.TheographicVerses, ReadTheographicVerses))
	read("cross-references.zip", into(&lib.CrossReferences, func(r io.Reader) ([]CrossReference, error) {
		data, readErr := io.ReadAll(r)
		if readErr != nil {
			return nil, fmt.Errorf("cross-references.zip: %w", readErr)
		}

		return ReadCrossReferencesZip(data)
	}))
	read("geocoding-ancient.jsonl", into(&lib.AncientPlaces, ReadAncientPlaces))
	read("geocoding-modern.jsonl", into(&lib.ModernPlaces, ReadModernPlaces))

	if err != nil {
		return nil, err
	}

	used, err := lib.apply(inc)
	if err != nil {
		return nil, err
	}

	if err := inc.check(lib.Verses, used); err != nil {
		return nil, err
	}

	return &lib, nil
}

// apply moves the references, reads the names and points the links inc lists,
// failing on a reference it cannot read or a marked-up name or a link to no
// record inc lacks, and returns the entries it used.
func (lib *Library) apply(inc *Inconsistencies) (map[string]bool, error) {
	used := map[string]bool{}

	for i := range lib.CrossReferences {
		c := &lib.CrossReferences[i]
		c.From = inc.verse(sourceCrossReferences, c.From, used)
		c.To = inc.verse(sourceCrossReferences, c.To, used)

		if c.ToEnd != (Ref{}) {
			c.ToEnd = inc.verse(sourceCrossReferences, c.ToEnd, used)
		}
	}

	for i := range lib.TIPNR {
		for j := range lib.TIPNR[i].Forms {
			if err := lib.TIPNR[i].Forms[j].apply(inc, used); err != nil {
				return nil, err
			}
		}
	}

	records := make(map[string]bool, len(lib.TIPNR))
	for _, e := range lib.TIPNR {
		records[e.ID] = true
	}

	for _, e := range lib.TIPNR {
		for _, relations := range [][]Relation{e.Fathers, e.Mothers, e.Siblings, e.Partners, e.Offspring} {
			for i := range relations {
				var err error
				if relations[i].ID, err = inc.relation(sourceTIPNR, relations[i].ID, records, used); err != nil {
					return nil, err
				}
			}
		}
	}

	for i := range lib.TheographicVerses {
		v := &lib.TheographicVerses[i]
		r, err := ParseOSIS(v.OSIS)
		if err != nil {
			return nil, fmt.Errorf("theographic-verses.json: %w", err)
		}

		v.OSIS = inc.verse(sourceTheographic, r, used).String()
	}

	for i := range lib.AncientPlaces {
		p := &lib.AncientPlaces[i]
		for j, osis := range p.Verses {
			r, err := ParseOSIS(osis)
			if err != nil {
				return nil, fmt.Errorf("geocoding-ancient.jsonl: %s: %w", p.ID, err)
			}

			p.Verses[j] = inc.verse(sourceGeocoding, r, used).String()
		}
	}

	return used, nil
}

// apply moves the form's verses and reads its names as inc lists them.
func (f *TIPNRForm) apply(inc *Inconsistencies, used map[string]bool) error {
	for i := range f.Mentions {
		f.Mentions[i].Ref = inc.verse(sourceTIPNR, f.Mentions[i].Ref, used)
	}

	var err error
	if f.Name, err = inc.name(sourceTIPNR, f.Name, used); err != nil {
		return err
	}

	for i := range f.OtherNames {
		if f.OtherNames[i], err = inc.name(sourceTIPNR, f.OtherNames[i], used); err != nil {
			return err
		}
	}

	return nil
}

// into returns a function that reads a file with readFile into dst.
func into[T any](dst *[]T, readFile func(io.Reader) ([]T, error)) func(io.Reader) error {
	return func(r io.Reader) error {
		records, err := readFile(r)
		*dst = records

		return err
	}
}
