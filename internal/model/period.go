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

type PeriodSchema struct {
	Head `yaml:",inline"`

	DependentRequired DatedDependentRequired `yaml:"dependentRequired"`
	DependentSchemas  DatedDependentSchemas  `yaml:"dependentSchemas"`
	Properties        PeriodProperties       `yaml:"properties"`
}

type PeriodProperties struct {
	Aliases       Property `validate:"required" yaml:"aliases"`
	InstanceOf    Property `validate:"required" yaml:"instance_of"`
	Participant   Property `validate:"required" yaml:"participant"`
	Follows       Property `validate:"required" yaml:"follows"`
	PointInTime   Property `validate:"required" yaml:"point_in_time"`
	StartTime     Property `validate:"required" yaml:"start_time"`
	EndTime       Property `validate:"required" yaml:"end_time"`
	Chronology    Property `validate:"required" yaml:"chronology"`
	Sources       Property `validate:"required" yaml:"sources"`
	Certainty     Property `validate:"required" yaml:"certainty"`
	Wikidata      Property `validate:"required" yaml:"wikidata"`
	TheographicID Property `validate:"required" yaml:"theographic_id"`
}
