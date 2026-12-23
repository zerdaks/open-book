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

type EventSchema struct {
	Head `yaml:",inline"`

	DependentRequired DatedDependentRequired `yaml:"dependentRequired"`
	DependentSchemas  DatedDependentSchemas  `yaml:"dependentSchemas"`
	Properties        EventProperties        `yaml:"properties"`
}

type EventProperties struct {
	Aliases       Property `validate:"required" yaml:"aliases"`
	InstanceOf    Property `validate:"required" yaml:"instance_of"`
	PartOf        Property `validate:"required" yaml:"part_of"`
	Participant   Property `validate:"required" yaml:"participant"`
	Location      Property `validate:"required" yaml:"location"`
	TimePeriod    Property `validate:"required" yaml:"time_period"`
	Follows       Property `validate:"required" yaml:"follows"`
	Verses        Property `validate:"required" yaml:"verses"`
	PointInTime   Property `validate:"required" yaml:"point_in_time"`
	StartTime     Property `validate:"required" yaml:"start_time"`
	EndTime       Property `validate:"required" yaml:"end_time"`
	Chronology    Property `validate:"required" yaml:"chronology"`
	Sources       Property `validate:"required" yaml:"sources"`
	Certainty     Property `validate:"required" yaml:"certainty"`
	Wikidata      Property `validate:"required" yaml:"wikidata"`
	TheographicID Property `validate:"required" yaml:"theographic_id"`
}
