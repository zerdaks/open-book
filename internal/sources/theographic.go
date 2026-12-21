package sources

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Theographic publishes each table as a JSON array of records, each with an
// "id" (such as "recPXtuWYdjyghv7R") and its "fields". Links between records
// are lists of those ids.

// TheographicPerson is one record of people.json.
type TheographicPerson struct {
	ID           string `json:"-"`
	Lookup       string `json:"personLookup"`
	Name         string `json:"name"`
	DisplayTitle string `json:"displayTitle"`
	// AlsoCalled lists other names, separated by commas, such as "Ner,Jehiel".
	AlsoCalled string `json:"alsoCalled"`
	Surname    string `json:"surname"`
	Gender     string `json:"gender"`
	BirthYear  string `json:"birthYear"`
	DeathYear  string `json:"deathYear"`
	BirthPlace IDs    `json:"birthPlace"`
	DeathPlace IDs    `json:"deathPlace"`
	Father     IDs    `json:"father"`
	Mother     IDs    `json:"mother"`
	Partners   IDs    `json:"partners"`
	Siblings   IDs    `json:"siblings"`
	// HalfSiblingsSameFather and HalfSiblingsSameMother list half-siblings,
	// sharing only the father or only the mother.
	HalfSiblingsSameFather IDs `json:"halfSiblingsSameFather"`
	HalfSiblingsSameMother IDs `json:"halfSiblingsSameMother"`
	MemberOf               IDs `json:"memberOf"`
	Verses                 IDs `json:"verses"`
}

// TheographicPlace is one record of places.json.
type TheographicPlace struct {
	ID           string `json:"-"`
	Lookup       string `json:"placeLookup"`
	DisplayTitle string `json:"displayTitle"`
	ESVName      string `json:"esvName"`
	KJVName      string `json:"kjvName"`
	// Aliases lists other names, such as "Field of Blood", and OtherNames the
	// records of other places that are the same place under another name.
	Aliases     string `json:"aliases"`
	OtherNames  IDs    `json:"otherNames"`
	FeatureType string `json:"featureType"`
	// PartOf lists the places it lies in.
	PartOf    IDs    `json:"partOf"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	// OpenBibleURI is the address of its OpenBible.info place, such as
	// "https://www.openbible.info/geo/ancient/a6d9af3".
	OpenBibleURI string `json:"openBibleUri"`
	Verses       IDs    `json:"verses"`
}

// openBibleAncient begins the address of every OpenBible.info place.
const openBibleAncient = "https://www.openbible.info/geo/ancient/"

// OpenBibleID returns the OpenBible.info ID its OpenBibleURI links to, such as
// "a6d9af3", or "" if it links to none.
func (p TheographicPlace) OpenBibleID() string {
	id, ok := strings.CutPrefix(p.OpenBibleURI, openBibleAncient)
	if !ok || strings.Contains(id, "/") {
		return ""
	}

	return id
}

// TheographicEvent is one record of events.json.
type TheographicEvent struct {
	ID           string `json:"-"`
	EventID      int    `json:"eventID"`
	Title        string `json:"title"`
	StartDate    string `json:"startDate"`
	Duration     string `json:"duration"`
	Participants IDs    `json:"participants"`
	Groups       IDs    `json:"groups"`
	Locations    IDs    `json:"locations"`
	PartOf       IDs    `json:"partOf"`
	Predecessor  IDs    `json:"predecessor"`
	Verses       IDs    `json:"verses"`
}

// TheographicGroup is one record of peopleGroups.json.
type TheographicGroup struct {
	ID      string `json:"-"`
	Name    string `json:"groupName"`
	Members IDs    `json:"members"`
	// PartOf lists the groups it belongs to, such as a clan's tribe.
	PartOf IDs `json:"partOf"`
}

// TheographicVerse is one record of verses.json, with the people, places and
// events it involves.
type TheographicVerse struct {
	ID     string `json:"-"`
	OSIS   string `json:"osisRef"`
	People IDs    `json:"people"`
	Places IDs    `json:"places"`
	Events IDs    `json:"event"`
}

// IDs is a list of Theographic record ids.
type IDs []string

// ReadTheographicPeople reads people.json.
func ReadTheographicPeople(r io.Reader) ([]TheographicPerson, error) {
	return readTheographic(r, "people", func(p *TheographicPerson, id string) { p.ID = id })
}

// ReadTheographicPlaces reads places.json.
func ReadTheographicPlaces(r io.Reader) ([]TheographicPlace, error) {
	return readTheographic(r, "places", func(p *TheographicPlace, id string) { p.ID = id })
}

// ReadTheographicEvents reads events.json.
func ReadTheographicEvents(r io.Reader) ([]TheographicEvent, error) {
	return readTheographic(r, "events", func(e *TheographicEvent, id string) { e.ID = id })
}

// ReadTheographicGroups reads peopleGroups.json.
func ReadTheographicGroups(r io.Reader) ([]TheographicGroup, error) {
	return readTheographic(r, "people groups", func(g *TheographicGroup, id string) { g.ID = id })
}

// ReadTheographicVerses reads verses.json.
func ReadTheographicVerses(r io.Reader) ([]TheographicVerse, error) {
	return readTheographic(r, "verses", func(v *TheographicVerse, id string) { v.ID = id })
}

// readTheographic reads a table's records into T, setting each one's id.
func readTheographic[T any](r io.Reader, table string, setID func(*T, string)) ([]T, error) {
	var records []struct {
		ID     string `json:"id"`
		Fields T      `json:"fields"`
	}

	if err := json.NewDecoder(r).Decode(&records); err != nil {
		return nil, fmt.Errorf("theographic %s: %w", table, err)
	}

	result := make([]T, 0, len(records))

	for _, record := range records {
		setID(&record.Fields, record.ID)
		result = append(result, record.Fields)
	}

	return result, nil
}
