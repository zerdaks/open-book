package notes

import (
	"cmp"
	"slices"

	"github.com/zerdaks/open-book/internal/model"
)

// PlacesIn returns the places located in the place, by file name. The place is
// the name of its file, such as "canaan-land".
func (n *Notes) PlacesIn(place string) []model.Link {
	var places []model.Link

	for name, other := range n.Places {
		if other.LocatedIn.Note == place {
			places = append(places, model.Link{Note: name})
		}
	}

	slices.SortFunc(places, func(a, b model.Link) int { return cmp.Compare(a.Note, b.Note) })

	return places
}

// BornIn returns everyone born in the place, eldest first.
func (n *Notes) BornIn(place string) []model.Link {
	var people []model.Link

	for name, person := range n.People {
		if person.PlaceOfBirth.Note == place {
			people = append(people, model.Link{Note: name})
		}
	}

	return n.eldestFirst(people)
}

// DiedIn returns everyone who died in the place, eldest first.
func (n *Notes) DiedIn(place string) []model.Link {
	var people []model.Link

	for name, person := range n.People {
		if person.PlaceOfDeath.Note == place {
			people = append(people, model.Link{Note: name})
		}
	}

	return n.eldestFirst(people)
}

// EventsAt returns the events that happened at the place, earliest first.
func (n *Notes) EventsAt(place string) []model.Link {
	var events []model.Link

	for name, event := range n.Events {
		for _, location := range event.Location {
			if location.Note == place {
				events = append(events, model.Link{Note: name})
			}
		}
	}

	return n.earliestEventFirst(events)
}
