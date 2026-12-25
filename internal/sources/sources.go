// Package sources loads the downloaded source files.
package sources

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/zerdaks/open-book/internal/source"
)

var errUsedID = errors.New("ID is already used")

// Sources holds every source's entries by ID, except the Bible text and the
// cross-references.
type Sources struct {
	BibleText         []source.Verse // in the Bible's order
	TheographicPeople map[string]source.TheographicPerson
	TheographicPlaces map[string]source.TheographicPlace
	TheographicGroups map[string]source.TheographicGroup
	TheographicEvents map[string]source.TheographicEvent
	TheographicVerses map[string]source.TheographicVerse
	TIPNR             map[string]source.TIPNREntry
	AncientPlaces     map[string]source.AncientPlace
	ModernPlaces      map[string]source.ModernPlace
	CrossReferences   map[string][]source.CrossReference // by the verse they are from, such as "Gen.12.1"
}

// Load reads the ten files in the folder, and stops at the first bad one.
func Load(folder fs.FS) (*Sources, error) {
	bibleText, err := read(folder, "bsb.txt", source.ReadBibleText)
	if err != nil {
		return nil, err
	}

	people, err := readByID(folder, "theographic-people.json", source.ReadTheographicPeople,
		func(person source.TheographicPerson) string { return person.ID })
	if err != nil {
		return nil, err
	}

	places, err := readByID(folder, "theographic-places.json", source.ReadTheographicPlaces,
		func(place source.TheographicPlace) string { return place.ID })
	if err != nil {
		return nil, err
	}

	groups, err := readByID(folder, "theographic-people-groups.json", source.ReadTheographicGroups,
		func(group source.TheographicGroup) string { return group.ID })
	if err != nil {
		return nil, err
	}

	events, err := readByID(folder, "theographic-events.json", source.ReadTheographicEvents,
		func(event source.TheographicEvent) string { return event.ID })
	if err != nil {
		return nil, err
	}

	verses, err := readByID(folder, "theographic-verses.json", source.ReadTheographicVerses,
		func(verse source.TheographicVerse) string { return verse.ID })
	if err != nil {
		return nil, err
	}

	tipnr, err := readByID(folder, "tipnr.txt", source.ReadTIPNR,
		func(entry source.TIPNREntry) string { return entry.ID })
	if err != nil {
		return nil, err
	}

	ancientPlaces, err := readByID(folder, "geocoding-ancient.jsonl", source.ReadAncientPlaces,
		func(place source.AncientPlace) string { return place.ID })
	if err != nil {
		return nil, err
	}

	modernPlaces, err := readByID(folder, "geocoding-modern.jsonl", source.ReadModernPlaces,
		func(place source.ModernPlace) string { return place.ID })
	if err != nil {
		return nil, err
	}

	crossReferences, err := read(folder, "cross-references.zip", source.ReadCrossReferences)
	if err != nil {
		return nil, err
	}

	return &Sources{
		BibleText:         bibleText,
		TheographicPeople: people,
		TheographicPlaces: places,
		TheographicGroups: groups,
		TheographicEvents: events,
		TheographicVerses: verses,
		TIPNR:             tipnr,
		AncientPlaces:     ancientPlaces,
		ModernPlaces:      modernPlaces,
		CrossReferences:   byFrom(crossReferences),
	}, nil
}

// read reads one file with its reader, whose errors name the file.
func read[T any](folder fs.FS, name string, reader func([]byte) ([]T, error)) ([]T, error) {
	data, err := fs.ReadFile(folder, name)
	if err != nil {
		return nil, fmt.Errorf("reading source: %w", err)
	}

	return reader(data)
}

// readByID reads one file, and refuses an ID that two of its entries use.
func readByID[T any](folder fs.FS, name string, reader func([]byte) ([]T, error), id func(T) string) (map[string]T, error) {
	entries, err := read(folder, name, reader)
	if err != nil {
		return nil, err
	}

	byID := make(map[string]T, len(entries))

	for _, entry := range entries {
		if _, ok := byID[id(entry)]; ok {
			return nil, fmt.Errorf("%s: %w: %q", name, errUsedID, id(entry))
		}

		byID[id(entry)] = entry
	}

	return byID, nil
}

// byFrom keeps each verse's cross-references in the file's order.
func byFrom(crossReferences []source.CrossReference) map[string][]source.CrossReference {
	verses := map[string][]source.CrossReference{}

	for _, crossReference := range crossReferences {
		verses[crossReference.From] = append(verses[crossReference.From], crossReference)
	}

	return verses
}
