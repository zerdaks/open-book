package model

type Group struct {
	Aliases       []string `yaml:"aliases"`
	InstanceOf    string   `yaml:"instance_of"`
	PartOf        string   `yaml:"part_of"`
	Sources       []string `yaml:"sources"`
	Certainty     string   `yaml:"certainty"`
	Wikidata      string   `yaml:"wikidata"`
	TheographicID []string `yaml:"theographic_id"`
}

type GroupSchema struct {
	Head `yaml:",inline"`

	Properties GroupProperties `yaml:"properties"`
}

type GroupProperties struct {
	Aliases       Property `validate:"required" yaml:"aliases"`
	InstanceOf    Property `validate:"required" yaml:"instance_of"`
	PartOf        Property `validate:"required" yaml:"part_of"`
	Sources       Property `validate:"required" yaml:"sources"`
	Certainty     Property `validate:"required" yaml:"certainty"`
	Wikidata      Property `validate:"required" yaml:"wikidata"`
	TheographicID Property `validate:"required" yaml:"theographic_id"`
}
