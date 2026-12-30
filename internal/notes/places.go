package notes

import "github.com/zerdaks/open-book/internal/model"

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
