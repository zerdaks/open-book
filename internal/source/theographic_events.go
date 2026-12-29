package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

var errDuration = errors.New("not a duration")

// durationPart matches "7Y" and "6M" in "7Y6M".
var durationPart = regexp.MustCompile(`(\d+(?:\.\d+)?)([YMWD])`)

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
	months, days, err := monthsAndDays(e.Fields.Duration)
	if err != nil {
		return TheographicEventDates{}, err
	}

	if e.Fields.StartDate == "" {
		return TheographicEventDates{}, nil
	}

	start, err := e.Fields.StartDate.date()
	if err != nil {
		return TheographicEventDates{}, err
	}

	end := start.AddDate(0, months, days)
	if end.Year() == start.Year() {
		return TheographicEventDates{PointInTime: withoutYearZero(start.Year())}, nil
	}

	return TheographicEventDates{StartTime: withoutYearZero(start.Year()), EndTime: withoutYearZero(end.Year())}, nil
}

// monthsAndDays returns 90 months for "7Y6M", 30 months for "2.5Y", and 14 days for "2W". It
// drops part of a month or a day.
func monthsAndDays(duration string) (int, int, error) {
	if durationPart.ReplaceAllString(duration, "") != "" {
		return 0, 0, fmt.Errorf("%w: %q", errDuration, duration)
	}

	months, days := 0.0, 0.0

	for _, part := range durationPart.FindAllStringSubmatch(duration, -1) {
		amount, err := strconv.ParseFloat(part[1], 64)
		if err != nil {
			return 0, 0, fmt.Errorf("%w: %w", errDuration, err)
		}

		switch part[2] {
		case "Y":
			months += amount * 12
		case "M":
			months += amount
		case "W":
			days += amount * 7
		case "D":
			days += amount
		}
	}

	return int(months), int(days), nil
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

	return events, nil
}
