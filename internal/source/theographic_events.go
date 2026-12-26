package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

var errNoEvent = errors.New("link to an event that is not in the file")

// TheographicEvent is one event. Its lists hold other entries' IDs.
type TheographicEvent struct {
	ID     string                 `json:"id"     yaml:"id"` // "recSFDBpbT8HGEtyd"
	Fields TheographicEventFields `json:"fields" yaml:"fields"`
}

type TheographicEventFields struct {
	Title        string          `json:"title"        yaml:"title,omitempty"` // "Creation of all things"
	StartDate    TheographicDate `json:"startDate"    yaml:"start_date,omitempty"`
	Duration     string          `json:"duration"     yaml:"duration,omitempty"`     // "7D", in days, weeks, months or years
	Participants []string        `json:"participants" yaml:"participants,omitempty"` // people
	Groups       []string        `json:"groups"       yaml:"groups,omitempty"`
	Locations    []string        `json:"locations"    yaml:"locations,omitempty"`   // places
	PartOf       []string        `json:"partOf"       yaml:"part_of,omitempty"`     // events
	Predecessor  []string        `json:"predecessor"  yaml:"predecessor,omitempty"` // the event before it
	Verses       []string        `json:"verses"       yaml:"verses,omitempty"`
}

// ReadTheographicEvents reads theographic-events.json: a list of events.
func ReadTheographicEvents(file []byte) ([]TheographicEvent, error) {
	var events []TheographicEvent
	if err := json.Unmarshal(file, &events); err != nil {
		return nil, fmt.Errorf("theographic-events.json: %w", err)
	}

	if err := theographicEvents(events).check(); err != nil {
		return nil, fmt.Errorf("theographic-events.json: %w", err)
	}

	return events, nil
}

// theographicEvents is every event in the file.
type theographicEvents []TheographicEvent

// check returns the first rule that the events break.
func (e theographicEvents) check() error {
	rules := []func() error{
		e.eventLinksAreToEvents,
	}

	for _, rule := range rules {
		if err := rule(); err != nil {
			return err
		}
	}

	return nil
}

// eventLinksAreToEvents checks that the event each one is part of, and the one before it, are in the file.
func (e theographicEvents) eventLinksAreToEvents() error {
	ids := make(map[string]bool, len(e))
	for _, event := range e {
		ids[event.ID] = true
	}

	for _, event := range e {
		for _, id := range slices.Concat(event.Fields.PartOf, event.Fields.Predecessor) {
			if !ids[id] {
				return fmt.Errorf("%s: %w: %q", event.ID, errNoEvent, id)
			}
		}
	}

	return nil
}
