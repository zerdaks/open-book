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
	Certainty            string    `json:"certainty,omitempty"`
	Events               []Link    `json:"events"`
	Mentions             []Link    `json:"mentions"`
	Sources              []string  `json:"sources"`
}

// NewPlace takes the name of a place's file, such as "haran-city", which must
// be in all.Places.
func NewPlace(all *notes.Notes, file string) Place {
	place := all.Places[file]

	return Place{
		Name:                 place.Aliases.Name(),
		OtherNames:           place.Aliases[1:],
		Types:                append([]string{}, place.PlaceType...), // not nil
		LocatedIn:            maybeLink(all, place.LocatedIn, linkToPlace),
		PlacesIn:             links(all, all.PlacesIn(file), linkToPlace),
		SaidToBeTheSameAs:    links(all, place.SaidToBeTheSameAs, linkToPlace),
		BornHere:             links(all, all.BornIn(file), linkToPerson),
		DiedHere:             links(all, all.DiedIn(file), linkToPerson),
		Borders:              linksToBorders(all, all.BordersOf(file)),
		Coordinates:          place.CoordinateLocation,
		CoordinateConfidence: place.CoordinateConfidence,
		Certainty:            place.Certainty,
		Events:               links(all, all.EventsAt(file), linkToEvent),
		Mentions:             linksToVerses(all.Mentions(file)),
		Sources:              place.Sources,
	}
}

// linksToBorders links to every verse of each border, as a border has no page.
func linksToBorders(all *notes.Notes, borders []model.Border) []Link {
	made := make([]Link, 0, len(borders)) // not nil

	for _, border := range borders {
		made = append(made, links(all, border.Verses, linkToVerse)...)
	}

	return made
}
