package model

import "cmp"

type Event struct {
	Aliases       Aliases  `yaml:"aliases"`
	InstanceOf    string   `yaml:"instance_of"`
	PartOf        Link     `yaml:"part_of"`
	Participant   []Link   `yaml:"participant"`
	Location      []Link   `yaml:"location"`
	TimePeriod    Link     `yaml:"time_period"`
	Follows       Link     `yaml:"follows"`
	Verses        []Link   `yaml:"verses"`
	PointInTime   Year     `yaml:"point_in_time"`
	StartTime     Year     `yaml:"start_time"`
	EndTime       Year     `validate:"omitempty,gtefield=StartTime" yaml:"end_time"`
	Chronology    string   `yaml:"chronology"`
	Sources       []string `yaml:"sources"`
	Certainty     string   `yaml:"certainty"`
	Wikidata      string   `yaml:"wikidata"`
	TheographicID []string `yaml:"theographic_id"`
}

// Year returns when it happened or started, or 0 if it has no date.
func (e Event) Year() Year {
	return cmp.Or(e.PointInTime, e.StartTime)
}

// When returns "1996 BC", "2126 BC to 1921 BC", or "" if it has no date.
func (e Event) When() string {
	return when(e.PointInTime, e.StartTime, e.EndTime)
}
