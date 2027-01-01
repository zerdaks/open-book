package pages

import (
	"github.com/zerdaks/open-book/internal/model"
	"github.com/zerdaks/open-book/internal/notes"
)

// Place is what a place's page shows.
type Place struct {
	Name                 string    `json:"name"`
	OtherNames           []string  `json:"other_names"`
	Types                []string  `json:"types"` // "region", "settlement"
	LocatedIn            *Link     `json:"located_in,omitempty"`
	PlacesIn             []Link    `json:"places_in"`
	SaidToBeTheSameAs    []Link    `json:"said_to_be_the_same_as"`
	BornHere             []Link    `json:"born_here"`
	DiedHere             []Link    `json:"died_here"`
	Borders              []Link    `json:"borders"`
	Coordinates          []float64 `json:"coordinate_location,omitempty"` // latitude and longitude
	CoordinateConfidence int       `json:"coordinate_confidence,omitempty"`
	Events               []Link    `json:"events"`
	Mentions             []Mention `json:"mentions"`
	Wikidata             string    `json:"wikidata,omitempty"`
	Sources              []string  `json:"sources"`
}

// NewPlace takes the name of a place's file, such as "haran-city", which must
// be in all.Places.
func NewPlace(all *notes.Notes, file string) Place {
	place := all.Places[file]

	return Place{
		Name:                 place.Aliases.Name(),
		OtherNames:           place.Aliases.OtherNames(),
		Types:                append([]string{}, place.PlaceType...), // not nil
		LocatedIn:            maybeLink(all, place.LocatedIn, linkToPlace),
		PlacesIn:             links(all, all.Relations.Notes[file].Places, linkToPlace),
		SaidToBeTheSameAs:    links(all, place.SaidToBeTheSameAs, linkToPlace),
		BornHere:             links(all, all.Relations.Notes[file].BornHere, linkToPerson),
		DiedHere:             links(all, all.Relations.Notes[file].DiedHere, linkToPerson),
		Borders:              linksToBorders(all, all.Relations.Notes[file].Borders),
		Coordinates:          place.CoordinateLocation,
		CoordinateConfidence: place.CoordinateConfidence,
		Events:               links(all, all.Relations.Notes[file].Events, linkToEvent),
		Mentions:             newMentions(all, file),
		Wikidata:             place.Wikidata,
		Sources:              place.Sources,
	}
}

// linksToBorders links to every verse of each border, as a border has no page.
func linksToBorders(all *notes.Notes, borders []model.Link) []Link {
	made := make([]Link, 0, len(borders)) // not nil

	for _, border := range borders {
		made = append(made, links(all, all.Borders[border.Note].Verses, linkToVerse)...)
	}

	return made
}
