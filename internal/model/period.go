package model

import "cmp"

type Period struct {
	Aliases       Aliases  `yaml:"aliases"`
	InstanceOf    string   `yaml:"instance_of"`
	Participant   []Link   `yaml:"participant"`
	Follows       Link     `yaml:"follows"`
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
func (p Period) Year() Year {
	return cmp.Or(p.PointInTime, p.StartTime)
}

// When returns "1996 BC", "2126 BC to 1921 BC", or "" if it has no date.
func (p Period) When() string {
	return when(p.PointInTime, p.StartTime, p.EndTime)
}
