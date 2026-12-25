package source

import (
	"encoding/json"
	"fmt"
)

// TheographicEvent is one event in Theographic. The lists hold the IDs of its
// other entries, such as "recSFDBpbT8HGEtyd".
type TheographicEvent struct {
	ID     string                 `json:"id"` // "recSFDBpbT8HGEtyd"
	Fields TheographicEventFields `json:"fields"`
}

type TheographicEventFields struct {
	Title        string          `json:"title"` // "Creation of all things"
	StartDate    TheographicDate `json:"startDate"`
	Duration     string          `json:"duration"`     // "7D", in days, weeks, months or years
	Participants []string        `json:"participants"` // people
	Groups       []string        `json:"groups"`
	Locations    []string        `json:"locations"`   // places
	PartOf       []string        `json:"partOf"`      // events
	Predecessor  []string        `json:"predecessor"` // the event before it
	Verses       []string        `json:"verses"`
}

// ReadTheographicEvents reads theographic-events.json: a list of events.
func ReadTheographicEvents(file []byte) ([]TheographicEvent, error) {
	var events []TheographicEvent
	if err := json.Unmarshal(file, &events); err != nil {
		return nil, fmt.Errorf("theographic-events.json: %w", err)
	}

	return events, nil
}
