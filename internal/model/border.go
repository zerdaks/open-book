package model

type Border struct {
	Aliases      []string `yaml:"aliases"`
	InstanceOf   string   `yaml:"instance_of"`
	Verses       []string `yaml:"verses"`
	BorderOf     string   `yaml:"border_of"`
	BorderPlaces []string `yaml:"border_places"`
	Style        int      `yaml:"style"`
	Sources      []string `yaml:"sources"`
}

type BorderSchema struct {
	Head `yaml:",inline"`

	Properties BorderProperties `yaml:"properties"`
}

type BorderProperties struct {
	Aliases      Property `validate:"required" yaml:"aliases"`
	InstanceOf   Property `validate:"required" yaml:"instance_of"`
	Verses       Property `validate:"required" yaml:"verses"`
	BorderOf     Property `validate:"required" yaml:"border_of"`
	BorderPlaces Property `validate:"required" yaml:"border_places"`
	Style        Property `validate:"required" yaml:"style"`
	Sources      Property `validate:"required" yaml:"sources"`
}
