package model

import "cmp"

type Period struct {
	Aliases       Aliases  `yaml:"aliases,omitempty"`
	InstanceOf    string   `yaml:"instance_of,omitempty"`
	Participant   []Link   `yaml:"participant,omitempty"`
	Follows       Link     `yaml:"follows,omitempty"`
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
func (p Period) Year() Year {
	return cmp.Or(p.PointInTime, p.StartTime)
}

// When returns "1996 BC", "2126 BC to 1921 BC", or "" if it has no date.
func (p Period) When() string {
	return when(p.PointInTime, p.StartTime, p.EndTime)
}

func (p Period) withInstanceOf() any { p.InstanceOf = "period"; return p }

func (p Period) withShortName() any { p.Aliases = p.Aliases.withShortName(); return p }

func (p Period) withChronology() any {
	if p.Year() != 0 {
		p.Chronology = "traditional"
	}

	return p
}
