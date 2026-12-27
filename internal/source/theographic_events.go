package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
)

var (
	errNoEvent  = errors.New("link to an event that is not in the file")
	errDuration = errors.New("not a duration")
)

// durationPart matches "7Y" and "6M" in "7Y6M".
var durationPart = regexp.MustCompile(`(\d+(?:\.\d+)?)([YMWD])`)

var partsInAYear = map[string]float64{"Y": 1, "M": 12, "W": 52, "D": 365}

// TheographicEvent is one event. Its lists hold other entries' IDs.
type TheographicEvent struct {
	ID     string                 `json:"id"     yaml:"id"` // "recSFDBpbT8HGEtyd"
	Fields TheographicEventFields `json:"fields" yaml:"fields"`
}

type TheographicEventFields struct {
	Title        string                `json:"title"        yaml:"title,omitempty"` // "Creation of all things"
	StartDate    TheographicDate       `json:"startDate"    yaml:"start_date,omitempty"`
	Duration     string                `json:"duration"     yaml:"duration,omitempty"`     // "7D", in days, weeks, months or years
	Dates        TheographicEventDates `json:"-"            yaml:",inline"`                // worked out, not in the file
	Participants []string              `json:"participants" yaml:"participants,omitempty"` // people
	Groups       []string              `json:"groups"       yaml:"groups,omitempty"`
	Locations    []string              `json:"locations"    yaml:"locations,omitempty"`   // places
	PartOf       []string              `json:"partOf"       yaml:"part_of,omitempty"`     // events
	Predecessor  []string              `json:"predecessor"  yaml:"predecessor,omitempty"` // the event before it
	Verses       []string              `json:"verses"       yaml:"verses,omitempty"`
}

// TheographicEventDates has a point in time, or a start and an end, or nothing if there is no
// date. Its years are as TheographicDate.Year counts them.
type TheographicEventDates struct {
	PointInTime int `yaml:"point_in_time,omitempty"`
	StartTime   int `yaml:"start_time,omitempty"`
	EndTime     int `yaml:"end_time,omitempty"`
}

// Dates works out the dates from StartDate and Duration.
func (e TheographicEvent) Dates() (TheographicEventDates, error) {
	years, err := wholeYears(e.Fields.Duration)
	if err != nil {
		return TheographicEventDates{}, err
	}

	if e.Fields.StartDate == "" {
		return TheographicEventDates{}, nil
	}

	start, err := e.Fields.StartDate.theographicYear()
	if err != nil {
		return TheographicEventDates{}, err
	}

	if years == 0 {
		return TheographicEventDates{PointInTime: withoutYearZero(start)}, nil
	}

	return TheographicEventDates{StartTime: withoutYearZero(start), EndTime: withoutYearZero(start + years)}, nil
}

// wholeYears returns 7 for "7Y6M", 1 for "18M", and 0 for "40D" or no duration.
func wholeYears(duration string) (int, error) {
	if durationPart.ReplaceAllString(duration, "") != "" {
		return 0, fmt.Errorf("%w: %q", errDuration, duration)
	}

	years := 0.0

	for _, part := range durationPart.FindAllStringSubmatch(duration, -1) {
		amount, err := strconv.ParseFloat(part[1], 64)
		if err != nil {
			return 0, fmt.Errorf("%w: %w", errDuration, err)
		}

		years += amount / partsInAYear[part[2]]
	}

	return int(years), nil
}

// ReadTheographicEvents reads theographic-events.json: a list of events.
func ReadTheographicEvents(file []byte) ([]TheographicEvent, error) {
	var events []TheographicEvent
	if err := json.Unmarshal(file, &events); err != nil {
		return nil, fmt.Errorf("theographic-events.json: %w", err)
	}

	for i, event := range events {
		dates, err := event.Dates()
		if err != nil {
			return nil, fmt.Errorf("theographic-events.json: %s: %w", event.ID, err)
		}

		events[i].Fields.Dates = dates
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
