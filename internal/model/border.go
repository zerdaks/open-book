package model

type Border struct {
	Aliases      Aliases  `yaml:"aliases"`
	InstanceOf   string   `yaml:"instance_of"`
	Verses       []Link   `yaml:"verses"`
	BorderOf     Link     `yaml:"border_of"`
	BorderPlaces []Link   `yaml:"border_places"`
	Style        int      `yaml:"style"`
	Sources      []string `yaml:"sources"`
}
