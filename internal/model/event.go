package model

import "cmp"

type Event struct {
	Aliases       Aliases  `yaml:"aliases,omitempty"`
	InstanceOf    string   `yaml:"instance_of,omitempty"`
	PartOf        Link     `yaml:"part_of,omitempty"`
	Participant   []Link   `yaml:"participant,omitempty"`
	Location      []Link   `yaml:"location,omitempty"`
	TimePeriod    Link     `yaml:"time_period,omitempty"`
	Follows       Link     `yaml:"follows,omitempty"`
	Verses        []Link   `yaml:"verses,omitempty"`
	PointInTime   Year     `yaml:"point_in_time,omitempty"`
	StartTime     Year     `yaml:"start_time,omitempty"`
	EndTime       Year     `validate:"omitempty,gtefield=StartTime" yaml:"end_time,omitempty"`
	Chronology    string   `yaml:"chronology,omitempty"`
	Sources       []string `yaml:"sources,omitempty"`
	Certainty     string   `yaml:"certainty,omitempty"`
	Wikidata      string   `yaml:"wikidata,omitempty"`
	TheographicID []string `yaml:"theographic_id,omitempty"`
}

// Year returns when it happened or started, or 0 if it has no date.
func (e Event) Year() Year {
	return cmp.Or(e.PointInTime, e.StartTime)
}

// When returns "1996 BC", "2126 BC to 1921 BC", or "" if it has no date.
func (e Event) When() string {
	return when(e.PointInTime, e.StartTime, e.EndTime)
}

func (e Event) withInstanceOf() any { e.InstanceOf = "event"; return e }

func (e Event) withShortName() any { e.Aliases = e.Aliases.withShortName(); return e }

func (e Event) withChronology() any {
	if e.Year() != 0 {
		e.Chronology = "traditional"
	}

	return e
}
