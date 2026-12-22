package model

type Event struct {
	Aliases       []string `yaml:"aliases"`
	InstanceOf    string   `yaml:"instance_of"`
	PartOf        string   `yaml:"part_of"`
	Participant   []string `yaml:"participant"`
	Location      []string `yaml:"location"`
	TimePeriod    string   `yaml:"time_period"`
	Follows       string   `yaml:"follows"`
	Verses        []string `yaml:"verses"`
	PointInTime   int      `yaml:"point_in_time"`
	StartTime     int      `yaml:"start_time"`
	EndTime       int      `validate:"omitempty,gtefield=StartTime" yaml:"end_time"`
	Chronology    string   `yaml:"chronology"`
	Sources       []string `yaml:"sources"`
	Certainty     string   `yaml:"certainty"`
	Wikidata      string   `yaml:"wikidata"`
	TheographicID []string `yaml:"theographic_id"`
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
