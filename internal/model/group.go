package model

type Group struct {
	Aliases       Aliases  `yaml:"aliases"`
	InstanceOf    string   `yaml:"instance_of"`
	PartOf        Link     `yaml:"part_of"`
	Sources       []string `yaml:"sources"`
	Certainty     string   `yaml:"certainty"`
	Wikidata      string   `yaml:"wikidata"`
	TheographicID []string `yaml:"theographic_id"`
}
