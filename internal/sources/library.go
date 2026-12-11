package sources

import (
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

// Load reads every file in Files from fsys, the download folder.
func Load(fsys fs.FS) (*Library, error) {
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
			err = fmt.Errorf("%w; run openbook fetch", err)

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

	return &lib, nil
}

// into returns a function that reads a file with readFile into dst.
func into[T any](dst *[]T, readFile func(io.Reader) ([]T, error)) func(io.Reader) error {
	return func(r io.Reader) error {
		records, err := readFile(r)
		*dst = records

		return err
	}
}
